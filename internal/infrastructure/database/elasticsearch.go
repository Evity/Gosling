package database

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"

	"GList/internal/infrastructure/config"
)

// ElasticsearchClient Elasticsearch 客户端封装
type ElasticsearchClient struct {
	client      *elasticsearch.Client
	cfg         config.ElasticsearchConfig
	indexPrefix string
}

// NewElasticsearchClient 创建 Elasticsearch 客户端
func NewElasticsearchClient(cfg config.ElasticsearchConfig) (*ElasticsearchClient, error) {
	esCfg := elasticsearch.Config{
		Addresses: cfg.Hosts,
	}

	if cfg.Username != "" && cfg.Password != "" {
		esCfg.Username = cfg.Username
		esCfg.Password = cfg.Password
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	// 测试连接
	res, err := client.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to get elasticsearch info: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	return &ElasticsearchClient{
		client:      client,
		cfg:         cfg,
		indexPrefix: cfg.IndexPrefix,
	}, nil
}

// Client 返回底层客户端
func (c *ElasticsearchClient) Client() *elasticsearch.Client {
	return c.client
}

// HealthCheck 健康检查
func (c *ElasticsearchClient) HealthCheck(ctx context.Context) error {
	res, err := c.client.Cluster.Health(
		c.client.Cluster.Health.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return fmt.Errorf("cluster health error: %s", res.String())
	}
	return nil
}

// buildIndexName 构建完整索引名
func (c *ElasticsearchClient) buildIndexName(index string) string {
	if c.indexPrefix == "" {
		return index
	}
	return c.indexPrefix + "_" + index
}

// Index 索引文档
func (c *ElasticsearchClient) Index(ctx context.Context, index, id string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      c.buildIndexName(index),
		DocumentID: id,
		Body:       bytes.NewReader(data),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("index request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return fmt.Errorf("index error: %s", res.String())
	}
	return nil
}

// Get 获取文档
func (c *ElasticsearchClient) Get(ctx context.Context, index, id string) ([]byte, error) {
	res, err := c.client.Get(
		c.buildIndexName(index),
		id,
		c.client.Get.WithContext(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("get request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.StatusCode == 404 {
		return nil, nil
	}

	if res.IsError() {
		return nil, fmt.Errorf("get error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	source, ok := result["_source"]
	if !ok {
		return nil, nil
	}

	return json.Marshal(source)
}

// Search 搜索文档
func (c *ElasticsearchClient) Search(ctx context.Context, index string, query map[string]interface{}) ([][]byte, int64, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, 0, fmt.Errorf("encode query: %w", err)
	}

	res, err := c.client.Search(
		c.client.Search.WithContext(ctx),
		c.client.Search.WithIndex(c.buildIndexName(index)),
		c.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return nil, 0, fmt.Errorf("search error: %s", res.String())
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("read response: %w", err)
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source json.RawMessage `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, 0, fmt.Errorf("decode response: %w", err)
	}

	docs := make([][]byte, len(result.Hits.Hits))
	for i, hit := range result.Hits.Hits {
		docs[i] = hit.Source
	}

	return docs, result.Hits.Total.Value, nil
}

// Delete 删除文档
func (c *ElasticsearchClient) Delete(ctx context.Context, index, id string) error {
	res, err := c.client.Delete(
		c.buildIndexName(index),
		id,
		c.client.Delete.WithContext(ctx),
		c.client.Delete.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("delete request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("delete error: %s", res.String())
	}
	return nil
}

// Exists 检查文档是否存在
func (c *ElasticsearchClient) Exists(ctx context.Context, index, id string) (bool, error) {
	res, err := c.client.Exists(
		c.buildIndexName(index),
		id,
		c.client.Exists.WithContext(ctx),
	)
	if err != nil {
		return false, fmt.Errorf("exists request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	return res.StatusCode == 200, nil
}

// BulkIndex 批量索引文档
func (c *ElasticsearchClient) BulkIndex(ctx context.Context, index string, docs map[string]interface{}) error {
	var buf strings.Builder
	fullIndex := c.buildIndexName(index)

	for id, doc := range docs {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": fullIndex,
				"_id":    id,
			},
		}
		metaJSON, err := json.Marshal(meta)
		if err != nil {
			return fmt.Errorf("marshal meta: %w", err)
		}
		docJSON, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("marshal doc: %w", err)
		}

		buf.Write(metaJSON)
		buf.WriteString("\n")
		buf.Write(docJSON)
		buf.WriteString("\n")
	}

	res, err := c.client.Bulk(
		strings.NewReader(buf.String()),
		c.client.Bulk.WithContext(ctx),
		c.client.Bulk.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("bulk request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return fmt.Errorf("bulk error: %s", res.String())
	}
	return nil
}

// CreateIndex 创建索引
func (c *ElasticsearchClient) CreateIndex(ctx context.Context, index string, mapping map[string]interface{}) error {
	body, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("marshal mapping: %w", err)
	}

	res, err := c.client.Indices.Create(
		c.buildIndexName(index),
		c.client.Indices.Create.WithContext(ctx),
		c.client.Indices.Create.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return fmt.Errorf("create index request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	if res.IsError() {
		return fmt.Errorf("create index error: %s", res.String())
	}
	return nil
}

// IndexExists 检查索引是否存在
func (c *ElasticsearchClient) IndexExists(ctx context.Context, index string) (bool, error) {
	res, err := c.client.Indices.Exists(
		[]string{c.buildIndexName(index)},
		c.client.Indices.Exists.WithContext(ctx),
	)
	if err != nil {
		return false, fmt.Errorf("index exists request: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck // best-effort cleanup

	return res.StatusCode == 200, nil
}
