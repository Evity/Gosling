package gamecatalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

type Service struct {
	demo         repo.CatalogStore
	live         repo.CatalogStore
	source       repo.GameCatalogSource
	allowLive    bool
	liveSources  map[gameAgg.SourceProvider]repo.LiveGameSource
	assembler    *assembler.GameCatalogAssembler
	now          func() time.Time
	workerCancel context.CancelFunc
	workerDone   chan struct{}
	workerMu     sync.Mutex
	bootID       string
	active       map[string]context.CancelFunc
	closing      bool
	workerErr    error
}

func NewService(demo, live repo.CatalogStore, demoSource repo.GameCatalogSource, allowLive bool, liveSources ...repo.LiveGameSource) *Service {
	providers := make(map[gameAgg.SourceProvider]repo.LiveGameSource, len(liveSources))
	for _, source := range liveSources {
		if source != nil {
			providers[source.Provider()] = source
		}
	}
	return &Service{demo: demo, live: live, source: demoSource, allowLive: allowLive, liveSources: providers, assembler: assembler.NewGameCatalogAssembler(), now: time.Now, active: make(map[string]context.CancelFunc)}
}

func (s *Service) Sources(ctx context.Context, modeValue string) (dto.CatalogSourcesResponseDTO, error) {
	mode, err := parseMode(modeValue)
	if err != nil {
		return dto.CatalogSourcesResponseDTO{}, err
	}
	if err = validContext(ctx); err != nil {
		return dto.CatalogSourcesResponseDTO{}, err
	}
	providers := []dto.CatalogSourceDTO{
		{Provider: string(gameAgg.SourceProviderIGDB), ConfigurationStatus: catalogSourceConfigNotChecked, ConnectionStatus: catalogSourceConnectionUnimplemented, Message: liveProviderNotImplementedMessage},
		{Provider: string(gameAgg.SourceProviderSteam), ConfigurationStatus: catalogSourceConfigNotChecked, ConnectionStatus: catalogSourceConnectionUnimplemented, Message: liveProviderNotImplementedMessage},
		{Provider: string(gameAgg.SourceProviderITAD), ConfigurationStatus: catalogSourceConfigNotChecked, ConnectionStatus: catalogSourceConnectionUnimplemented, Message: liveProviderNotImplementedMessage},
		{Provider: string(gameAgg.SourceProviderOpenCritic), ConfigurationStatus: "permission_pending", ConnectionStatus: catalogSourceConnectionUnimplemented, Message: "授权和可用查询端点尚未核实。"},
		{Provider: string(gameAgg.SourceProviderMetacritic), ConfigurationStatus: "access_unverified", ConnectionStatus: catalogSourceConnectionUnimplemented, Message: "没有已核实的官方数据接口。"},
	}
	for i := range providers {
		provider := gameAgg.SourceProvider(providers[i].Provider)
		if liveSource, ok := s.liveSources[provider]; ok {
			info := liveSource.Info()
			providers[i].Supported = info.Configured || info.Public
			providers[i].Capabilities = slices.Clone(info.Capabilities)
			if info.Public {
				providers[i].ConfigurationStatus = "public"
			} else if info.Configured {
				providers[i].ConfigurationStatus = "configured"
			} else {
				providers[i].ConfigurationStatus = "not_configured"
			}
			providers[i].ConnectionStatus = "not_verified"
			providers[i].Message = "连接将在实际读取时验证。"
			if info.Public {
				providers[i].Message = "公开读取不需要 API key；连接将在实际读取时验证。"
			}
			if !info.Configured && !info.Public {
				providers[i].Message = "此来源缺少服务端凭据，请先配置后再读取。"
			}
		}
	}
	if mode == gameAgg.CatalogModeDemo {
		providers = append([]dto.CatalogSourceDTO{{
			Provider: string(gameAgg.SourceProviderDemo), Supported: s.source != nil,
			ConfigurationStatus: "built_in", ConnectionStatus: "demo_data",
			Capabilities: []string{"search", "import", catalogCapabilityMetadata, catalogCapabilityRatings, catalogCapabilityOffers, "sync"},
			Message:      "仅使用仓库内标注为演示数据的样例。",
		}}, providers...)
	}
	for i := range providers {
		providers[i].Mode = string(mode)
	}
	return dto.CatalogSourcesResponseDTO{Mode: string(mode), AllowLive: s.allowLive, Sources: providers}, nil
}

func (s *Service) Search(ctx context.Context, modeValue, providerValue, query string) (dto.CatalogSearchResponseDTO, error) {
	mode, err := parseMode(modeValue)
	if err != nil {
		return dto.CatalogSearchResponseDTO{}, err
	}
	if _, err = s.storeFor(mode); err != nil {
		return dto.CatalogSearchResponseDTO{}, err
	}
	if err = validContext(ctx); err != nil {
		return dto.CatalogSearchResponseDTO{}, err
	}
	if len(query) > 200 {
		return dto.CatalogSearchResponseDTO{}, ErrInvalidInput
	}
	source, err := s.searchSource(mode, providerValue)
	if err != nil {
		return dto.CatalogSearchResponseDTO{}, err
	}
	candidates, err := source.Search(ctx, strings.TrimSpace(query))
	if err != nil {
		return dto.CatalogSearchResponseDTO{}, sourceError("search "+string(source.Provider()), err)
	}
	response := dto.CatalogSearchResponseDTO{Mode: string(mode), Candidates: make([]dto.CatalogCandidateDTO, 0, len(candidates)), SourceErrors: []dto.CatalogSourceErrorDTO{}}
	for _, candidate := range candidates {
		response.Candidates = append(response.Candidates, s.assembler.Candidate(candidate))
	}
	return response, nil
}

func (s *Service) searchSource(mode gameAgg.CatalogMode, providerValue string) (repo.GameCatalogSource, error) {
	if mode == gameAgg.CatalogModeDemo {
		if s.source == nil || s.source.Provider() != gameAgg.SourceProviderDemo || (providerValue != "" && providerValue != string(s.source.Provider())) {
			return nil, ErrSourceUnavailable
		}
		return s.source, nil
	}
	provider := gameAgg.SourceProvider(providerValue)
	if provider == "" {
		provider = gameAgg.SourceProviderIGDB
	}
	liveSource, ok := s.liveSources[provider]
	if !ok || (!liveSource.Info().Configured && !liveSource.Info().Public) {
		return nil, ErrSourceUnavailable
	}
	return liveSource, nil
}

func (s *Service) liveSource(provider gameAgg.SourceProvider) (repo.LiveGameSource, error) {
	if !s.allowLive {
		return nil, ErrLiveDisabled
	}
	source, ok := s.liveSources[provider]
	if !ok {
		return nil, ErrSourceUnavailable
	}
	info := source.Info()
	if !info.Configured && !info.Public {
		return nil, ErrSourceUnavailable
	}
	return source, nil
}

func sourceError(operation string, err error) error {
	var sourceErr *repo.GameSourceError
	if errors.As(err, &sourceErr) {
		return sourceErr
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func (s *Service) List(ctx context.Context, modeValue, query string, page, pageSize int) (dto.CatalogGameListResponseDTO, error) {
	mode, store, err := s.resolve(modeValue)
	if err != nil {
		return dto.CatalogGameListResponseDTO{}, err
	}
	if page < 1 || page > 1_000_000 || pageSize < 1 || pageSize > 100 || len(query) > 200 {
		return dto.CatalogGameListResponseDTO{}, ErrInvalidInput
	}
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogGameListResponseDTO{}, err
	}
	items := make([]gameAgg.CatalogGame, 0, len(state.Games))
	needle := strings.ToLower(strings.TrimSpace(query))
	for _, game := range state.Games {
		if needle == "" || strings.Contains(strings.ToLower(game.Name), needle) || strings.Contains(strings.ToLower(game.Developer), needle) || strings.Contains(strings.ToLower(game.Publisher), needle) {
			items = append(items, game)
		}
	}
	slices.SortFunc(items, func(left, right gameAgg.CatalogGame) int {
		if left.Name != right.Name {
			return strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
		}
		return strings.Compare(left.ID, right.ID)
	})
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := min(start+pageSize, total)
	result := dto.CatalogGameListResponseDTO{
		Mode: string(mode), Total: total, Page: page, PageSize: pageSize,
		TotalPages: (total + pageSize - 1) / pageSize,
		Games:      make([]dto.CatalogGameDTO, 0, end-start),
	}
	for _, item := range items[start:end] {
		result.Games = append(result.Games, s.assembler.Game(state, item))
	}
	return result, nil
}

func (s *Service) Game(ctx context.Context, modeValue, id string) (dto.CatalogGameDTO, error) {
	_, store, err := s.resolve(modeValue)
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	if id == "" {
		return dto.CatalogGameDTO{}, ErrInvalidInput
	}
	state, err := store.Snapshot(ctx)
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	item, exists := state.Games[id]
	if !exists {
		return dto.CatalogGameDTO{}, ErrGameNotFound
	}
	return s.assembler.Game(state, item), nil
}

func (s *Service) storeFor(mode gameAgg.CatalogMode) (repo.CatalogStore, error) {
	if mode == gameAgg.CatalogModeLive && !s.allowLive {
		return nil, ErrLiveDisabled
	}
	if mode == gameAgg.CatalogModeDemo && s.demo != nil {
		return s.demo, nil
	}
	if mode == gameAgg.CatalogModeLive && s.live != nil {
		return s.live, nil
	}
	return nil, errors.New("catalog store is unavailable")
}

func (s *Service) resolve(modeValue string) (gameAgg.CatalogMode, repo.CatalogStore, error) {
	mode, err := parseMode(modeValue)
	if err != nil {
		return "", nil, err
	}
	store, err := s.storeFor(mode)
	return mode, store, err
}

func parseMode(value string) (gameAgg.CatalogMode, error) {
	if value == "" || value == string(gameAgg.CatalogModeDemo) {
		return gameAgg.CatalogModeDemo, nil
	}
	if value == string(gameAgg.CatalogModeLive) {
		return gameAgg.CatalogModeLive, nil
	}
	return "", ErrInvalidInput
}

func validContext(ctx context.Context) error {
	if ctx == nil {
		return ErrInvalidInput
	}
	return ctx.Err()
}
