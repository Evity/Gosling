package assembler

import (
	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/application/dto"
)

// GameAssembler 游戏对象转换器
type GameAssembler struct{}

// NewGameAssembler 创建游戏对象转换器
func NewGameAssembler() *GameAssembler {
	return &GameAssembler{}
}

// ToDTO 将领域对象转换为 DTO
func (a *GameAssembler) ToDTO(game *gameAgg.GameAgg) *dto.GameDTO {
	if game == nil {
		return nil
	}

	result := &dto.GameDTO{
		ID:              game.ID(),
		Name:            game.Name(),
		Description:     game.Description(),
		Developer:       game.Developer(),
		Publisher:       game.Publisher(),
		Genres:          game.Genres(),
		Tags:            game.Tags(),
		MetacriticScore: game.MetacriticScore(),
		OpenCriticScore: game.OpenCriticScore(),
		IsOnSale:        game.IsOnSale(),
		UpdatedAt:       game.UpdatedAt(),
	}

	// 处理发布日期
	releaseDate := game.ReleaseDate()
	if !releaseDate.IsZero() {
		result.ReleaseDate = &releaseDate
	}

	// 处理当前价格
	currentPrice := game.CurrentPrice()
	if !currentPrice.IsZero() {
		result.CurrentPrice = &dto.PriceDTO{
			Price:    currentPrice.GetPrice(),
			Currency: currentPrice.GetCurrency().Code(),
			Time:     currentPrice.GetTime(),
		}
	}

	// 处理价格历史
	priceHistories := game.PriceHistories()
	if len(priceHistories) > 0 {
		result.PriceHistories = make([]dto.PriceDTO, len(priceHistories))
		for i, ph := range priceHistories {
			result.PriceHistories[i] = dto.PriceDTO{
				Price:    ph.GetPrice(),
				Currency: ph.GetCurrency().Code(),
				Time:     ph.GetTime(),
			}
		}
	}

	return result
}

// ToDTOList 将领域对象列表转换为 DTO 列表
func (a *GameAssembler) ToDTOList(games []*gameAgg.GameAgg) []dto.GameDTO {
	if games == nil {
		return nil
	}

	result := make([]dto.GameDTO, len(games))
	for i, game := range games {
		d := a.ToDTO(game)
		if d != nil {
			result[i] = *d
		}
	}
	return result
}

// ToListDTO 转换为分页列表 DTO
func (a *GameAssembler) ToListDTO(games []*gameAgg.GameAgg, total int64, page, pageSize int) *dto.GameListDTO {
	gameDTOs := a.ToDTOList(games)

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.GameListDTO{
		Games:      gameDTOs,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}
