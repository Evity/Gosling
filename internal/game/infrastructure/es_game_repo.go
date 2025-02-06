package infrastructure

import (
	"GList/internal/game/domain"
	"GList/pkg/esclient"
)

type ESGameRepository struct {
	client *esclient.Client
}

func NewESGameRepository(client *esclient.Client) domain.GameRepository {
	return &ESGameRepository{client: client}
}

func (r *ESGameRepository) FindByID(id string) (*domain.Game, error) {
	// 实现 ES 查询逻辑
	// ...
}

func (r *ESGameRepository) Save(game *domain.Game) error {
	// 实现 ES 存储逻辑
	// ...
}
