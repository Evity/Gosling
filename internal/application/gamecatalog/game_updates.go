package gamecatalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"GList/internal/application/dto"
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

func (s *Service) UpdateFields(ctx context.Context, id string, request dto.CatalogFieldPatchRequest) (dto.CatalogGameDTO, error) {
	_, store, err := s.resolve(request.Mode)
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	if id == "" || request.ExpectedRevision == 0 || !hasFieldChange(request) {
		return dto.CatalogGameDTO{}, ErrInvalidInput
	}
	for _, field := range request.ClearOverrides {
		if field != catalogFieldName && field != catalogFieldDescription && field != catalogFieldDeveloper && field != catalogFieldPublisher {
			return dto.CatalogGameDTO{}, ErrInvalidInput
		}
	}
	state, err := store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		item, exists := next.Games[id]
		if !exists {
			return ErrGameNotFound
		}
		if item.Revision != request.ExpectedRevision {
			return ErrRevisionConflict
		}
		if item.ManualOverrides == nil {
			item.ManualOverrides = make(map[string]string)
		}
		if request.Name != nil {
			item.Name = strings.TrimSpace(*request.Name)
			if item.Name == "" {
				return ErrInvalidInput
			}
			item.ManualOverrides["name"] = item.Name
		}
		if request.Description != nil {
			item.Description = *request.Description
			item.ManualOverrides["description"] = item.Description
		}
		if request.Developer != nil {
			item.Developer = *request.Developer
			item.ManualOverrides[catalogFieldDeveloper] = item.Developer
		}
		if request.Publisher != nil {
			item.Publisher = *request.Publisher
			item.ManualOverrides["publisher"] = item.Publisher
		}
		for _, field := range request.ClearOverrides {
			if _, exists := item.ManualOverrides[field]; !exists {
				continue
			}
			value, ok := sourceField(*next, id, field)
			if !ok {
				return fmt.Errorf("restore field %q: %w", field, ErrSourceUnavailable)
			}
			setCatalogField(&item, field, value)
			delete(item.ManualOverrides, field)
		}
		item.ManualRevision++
		item.Revision++
		item.UpdatedAt = s.now().UTC()
		next.Games[id] = item
		return nil
	})
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	item := state.Games[id]
	return s.assembler.Game(state, item), nil
}

func (s *Service) UpdateLink(ctx context.Context, id, providerValue string, request dto.CatalogLinkUpdateRequest) (dto.CatalogGameDTO, error) {
	mode, store, err := s.resolve(request.Mode)
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	if providerValue == "" {
		return dto.CatalogGameDTO{}, ErrInvalidInput
	}
	var source repo.GameCatalogSource
	if mode == gameAgg.CatalogModeDemo {
		if providerValue != string(gameAgg.SourceProviderDemo) || s.source == nil || s.source.Provider() != gameAgg.SourceProviderDemo {
			return dto.CatalogGameDTO{}, ErrSourceUnavailable
		}
		source = s.source
	} else {
		liveSource, sourceErr := s.liveSource(gameAgg.SourceProvider(providerValue))
		if sourceErr != nil {
			return dto.CatalogGameDTO{}, sourceErr
		}
		source = liveSource
	}
	if id == "" || request.ExternalID == "" || request.CandidateRevision == "" {
		return dto.CatalogGameDTO{}, ErrInvalidInput
	}
	candidate, err := source.Find(ctx, request.ExternalID)
	if errors.Is(err, repo.ErrGameCandidateNotFound) {
		return dto.CatalogGameDTO{}, ErrCandidateNotFound
	}
	if err != nil {
		return dto.CatalogGameDTO{}, fmt.Errorf("read candidate for link update: %w", err)
	}
	if candidate.CandidateRevision != request.CandidateRevision || candidate.Provider != gameAgg.SourceProvider(providerValue) {
		return dto.CatalogGameDTO{}, ErrRevisionConflict
	}
	linkID, err := newID("link_")
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	now := s.now().UTC()
	state, err := store.Transact(ctx, func(next *gameAgg.CatalogState) error {
		item, exists := next.Games[id]
		if !exists {
			return ErrGameNotFound
		}
		var current *gameAgg.ExternalGameLink
		for i := range next.Links {
			link := &next.Links[i]
			if link.GameID == id && link.Mode == mode && link.Provider == candidate.Provider && link.Status == gameAgg.SourceLinkConfirmed {
				current = link
				break
			}
		}
		if current == nil {
			if request.ExpectedRevision != 0 {
				return ErrRevisionConflict
			}
			next.Links = append(next.Links, gameAgg.ExternalGameLink{
				ID: linkID, GameID: id, Mode: mode, Provider: candidate.Provider,
				ExternalID: candidate.ExternalID, LinkRevision: 1, Status: gameAgg.SourceLinkConfirmed,
				MatchMethod: catalogLinkMatchUserConfirmed, Platforms: cloneStrings(candidate.Platforms), Edition: candidate.Edition,
				ConfirmedAt: timePointer(now),
			})
		} else {
			if current.LinkRevision != request.ExpectedRevision {
				return ErrRevisionConflict
			}
			if current.ExternalID == candidate.ExternalID {
				return nil
			}
			current.Status = gameAgg.SourceLinkRemoved
			next.Links = append(next.Links, gameAgg.ExternalGameLink{
				ID: linkID, GameID: id, Mode: mode, Provider: candidate.Provider,
				ExternalID: candidate.ExternalID, LinkRevision: current.LinkRevision + 1,
				Status: gameAgg.SourceLinkConfirmed, MatchMethod: catalogLinkMatchUserConfirmed,
				Platforms: cloneStrings(candidate.Platforms), Edition: candidate.Edition,
				ConfirmedAt: timePointer(now),
			})
		}
		item.Revision++
		item.UpdatedAt = now
		next.Games[id] = item
		return nil
	})
	if errors.Is(err, gameAgg.ErrDuplicateSourceMapping) {
		err = ErrLinkConflict
	}
	if err != nil {
		return dto.CatalogGameDTO{}, err
	}
	return s.assembler.Game(state, state.Games[id]), nil
}

func hasFieldChange(request dto.CatalogFieldPatchRequest) bool {
	return request.Name != nil || request.Description != nil || request.Developer != nil || request.Publisher != nil || len(request.ClearOverrides) > 0
}

func sourceField(state gameAgg.CatalogState, gameID, field string) (string, bool) {
	currentLinks := make(map[string]gameAgg.ExternalGameLink)
	for _, link := range state.Links {
		if link.GameID == gameID && link.Mode == state.Mode && link.Status == gameAgg.SourceLinkConfirmed {
			currentLinks[link.ID] = link
		}
	}
	for i := len(state.Metadata) - 1; i >= 0; i-- {
		metadata := state.Metadata[i]
		link, ok := currentLinks[metadata.LinkID]
		if !ok || metadata.LinkRevision != link.LinkRevision || metadata.Provider != link.Provider || metadata.ExternalID != link.ExternalID {
			continue
		}
		switch field {
		case "name":
			return metadata.Name, true
		case catalogFieldDescription:
			return metadata.Description, true
		case catalogFieldDeveloper:
			return metadata.Developer, true
		case "publisher":
			return metadata.Publisher, true
		default:
			return "", false
		}
	}
	return "", false
}

func setCatalogField(item *gameAgg.CatalogGame, field, value string) {
	switch field {
	case "name":
		item.Name = value
	case "description":
		item.Description = value
	case catalogFieldDeveloper:
		item.Developer = value
	case "publisher":
		item.Publisher = value
	}
}
