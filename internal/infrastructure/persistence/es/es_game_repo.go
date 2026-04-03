package persistence

import (
	"context"
	"encoding/json"
	"fmt"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

// ESClient Elasticsearch 客户端接口
type ESClient interface {
	Index(ctx context.Context, index, id string, body interface{}) error
	Get(ctx context.Context, index, id string) ([]byte, error)
	Search(ctx context.Context, index string, query map[string]interface{}) ([][]byte, int64, error)
	Delete(ctx context.Context, index, id string) error
	Exists(ctx context.Context, index, id string) (bool, error)
}

// ESGameRepository Elasticsearch 游戏仓储实现
type ESGameRepository struct {
	client    ESClient
	indexName string
}

// NewESGameRepository 创建 ES 游戏仓储
func NewESGameRepository(client ESClient) repo.GameRepository {
	return &ESGameRepository{
		client:    client,
		indexName: "games",
	}
}

// FindByID 根据ID查找游戏
func (r *ESGameRepository) FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error) {
	data, err := r.client.Get(ctx, r.indexName, id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	var doc GameDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("unmarshal game document: %w", err)
	}

	return doc.ToAggregate()
}

// FindByIDs 根据多个ID批量查找游戏
func (r *ESGameRepository) FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error) {
	games := make([]*gameAgg.GameAgg, 0, len(ids))
	for _, id := range ids {
		game, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if game != nil {
			games = append(games, game)
		}
	}
	return games, nil
}

// Search 搜索游戏
func (r *ESGameRepository) Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error) {
	esQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"name^3", "description", "developer", "publisher"},
			},
		},
		"from": offset,
		"size": limit,
	}

	results, total, err := r.client.Search(ctx, r.indexName, esQuery)
	if err != nil {
		return nil, 0, err
	}

	games := make([]*gameAgg.GameAgg, 0, len(results))
	for _, data := range results {
		var doc GameDocument
		if err := json.Unmarshal(data, &doc); err != nil {
			continue
		}
		game, err := doc.ToAggregate()
		if err != nil {
			continue
		}
		games = append(games, game)
	}

	return games, total, nil
}

// Save 保存游戏
func (r *ESGameRepository) Save(ctx context.Context, game *gameAgg.GameAgg) error {
	doc := NewGameDocument(game)
	return r.client.Index(ctx, r.indexName, game.ID(), doc)
}

// SaveAll 批量保存游戏
func (r *ESGameRepository) SaveAll(ctx context.Context, games []*gameAgg.GameAgg) error {
	for _, game := range games {
		if err := r.Save(ctx, game); err != nil {
			return err
		}
	}
	return nil
}

// Delete 删除游戏
func (r *ESGameRepository) Delete(ctx context.Context, id string) error {
	return r.client.Delete(ctx, r.indexName, id)
}

// Exists 检查游戏是否存在
func (r *ESGameRepository) Exists(ctx context.Context, id string) (bool, error) {
	return r.client.Exists(ctx, r.indexName, id)
}
