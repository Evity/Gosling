package clickhouse

import (
	"context"
	"fmt"
	"log"
	"time"

	"GList/internal/infrastructure/database"
)

// PriceRecord 价格记录
type PriceRecord struct {
	GameID        string    `ch:"game_id"`
	Price         float64   `ch:"price"`
	OriginalPrice float64   `ch:"original_price"`
	Currency      string    `ch:"currency"`
	DiscountPct   uint8     `ch:"discount_pct"`
	Source        string    `ch:"source"`
	RecordedAt    time.Time `ch:"recorded_at"`
}

// GameEvent 游戏事件
type GameEvent struct {
	EventID   string    `ch:"event_id"`
	GameID    string    `ch:"game_id"`
	UserID    string    `ch:"user_id"`
	EventType string    `ch:"event_type"`
	EventData string    `ch:"event_data"`
	CreatedAt time.Time `ch:"created_at"`
}

// PriceAnalytics 价格分析数据
type PriceAnalytics struct {
	GameID       string
	MinPrice     float64
	MaxPrice     float64
	AvgPrice     float64
	CurrentPrice float64
	LowestEver   float64
	RecordCount  uint64
}

// AnalyticsRepository ClickHouse 分析仓储
type AnalyticsRepository struct {
	client *database.ClickHouseClient
}

// NewAnalyticsRepository 创建分析仓储
func NewAnalyticsRepository(client *database.ClickHouseClient) *AnalyticsRepository {
	return &AnalyticsRepository{client: client}
}

// InitSchema 初始化 ClickHouse 表结构
func (r *AnalyticsRepository) InitSchema(ctx context.Context) error {
	// 创建价格历史表
	priceHistoryDDL := `
		CREATE TABLE IF NOT EXISTS price_history (
			game_id String,
			price Float64,
			original_price Float64,
			currency String,
			discount_pct UInt8,
			source String,
			recorded_at DateTime
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(recorded_at)
		ORDER BY (game_id, recorded_at)
		TTL recorded_at + INTERVAL 3 YEAR
	`
	if err := r.client.Exec(ctx, priceHistoryDDL); err != nil {
		return fmt.Errorf("create price_history table: %w", err)
	}

	// 创建游戏事件表
	gameEventsDDL := `
		CREATE TABLE IF NOT EXISTS game_events (
			event_id String,
			game_id String,
			user_id String,
			event_type String,
			event_data String,
			created_at DateTime
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(created_at)
		ORDER BY (game_id, created_at)
		TTL created_at + INTERVAL 1 YEAR
	`
	if err := r.client.Exec(ctx, gameEventsDDL); err != nil {
		return fmt.Errorf("create game_events table: %w", err)
	}

	// 创建每日价格统计物化视图
	dailyStatsDDL := `
		CREATE MATERIALIZED VIEW IF NOT EXISTS price_daily_stats
		ENGINE = SummingMergeTree()
		PARTITION BY toYYYYMM(date)
		ORDER BY (game_id, date)
		AS SELECT
			game_id,
			toDate(recorded_at) as date,
			min(price) as min_price,
			max(price) as max_price,
			avg(price) as avg_price,
			count() as record_count
		FROM price_history
		GROUP BY game_id, toDate(recorded_at)
	`
	if err := r.client.Exec(ctx, dailyStatsDDL); err != nil {
		log.Printf("[clickhouse] create daily stats materialized view: %v", err)
	}

	return nil
}

// InsertPriceRecord 插入价格记录
func (r *AnalyticsRepository) InsertPriceRecord(ctx context.Context, record *PriceRecord) error {
	query := `INSERT INTO price_history (game_id, price, original_price, currency, discount_pct, source, recorded_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	return r.client.Exec(ctx, query,
		record.GameID, record.Price, record.OriginalPrice,
		record.Currency, record.DiscountPct, record.Source, record.RecordedAt,
	)
}

// InsertPriceRecordsBatch 批量插入价格记录
func (r *AnalyticsRepository) InsertPriceRecordsBatch(ctx context.Context, records []*PriceRecord) error {
	if len(records) == 0 {
		return nil
	}

	batch, err := r.client.PrepareBatch(ctx,
		"INSERT INTO price_history (game_id, price, original_price, currency, discount_pct, source, recorded_at)",
	)
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}

	for _, record := range records {
		err := batch.Append(
			record.GameID, record.Price, record.OriginalPrice,
			record.Currency, record.DiscountPct, record.Source, record.RecordedAt,
		)
		if err != nil {
			return fmt.Errorf("append record: %w", err)
		}
	}

	return batch.Send()
}

// InsertGameEvent 插入游戏事件
func (r *AnalyticsRepository) InsertGameEvent(ctx context.Context, event *GameEvent) error {
	query := `INSERT INTO game_events (event_id, game_id, user_id, event_type, event_data, created_at) VALUES (?, ?, ?, ?, ?, ?)`
	return r.client.Exec(ctx, query,
		event.EventID, event.GameID, event.UserID,
		event.EventType, event.EventData, event.CreatedAt,
	)
}

// GetPriceHistory 获取价格历史
func (r *AnalyticsRepository) GetPriceHistory(ctx context.Context, gameID string, days int) ([]*PriceRecord, error) {
	query := `
		SELECT game_id, price, original_price, currency, discount_pct, source, recorded_at
		FROM price_history
		WHERE game_id = ? AND recorded_at >= now() - INTERVAL ? DAY
		ORDER BY recorded_at DESC
	`

	rows, err := r.client.Query(ctx, query, gameID, days)
	if err != nil {
		return nil, fmt.Errorf("query price history: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var records []*PriceRecord
	for rows.Next() {
		var record PriceRecord
		if err := rows.Scan(
			&record.GameID, &record.Price, &record.OriginalPrice,
			&record.Currency, &record.DiscountPct, &record.Source, &record.RecordedAt,
		); err != nil {
			return nil, fmt.Errorf("scan record: %w", err)
		}
		records = append(records, &record)
	}

	return records, rows.Err()
}

// GetPriceAnalytics 获取价格分析数据
func (r *AnalyticsRepository) GetPriceAnalytics(ctx context.Context, gameID string) (*PriceAnalytics, error) {
	query := `
		SELECT
			game_id,
			min(price) as min_price,
			max(price) as max_price,
			avg(price) as avg_price,
			argMax(price, recorded_at) as current_price,
			count() as record_count
		FROM price_history
		WHERE game_id = ?
		GROUP BY game_id
	`

	row := r.client.QueryRow(ctx, query, gameID)

	var analytics PriceAnalytics
	err := row.Scan(
		&analytics.GameID,
		&analytics.MinPrice,
		&analytics.MaxPrice,
		&analytics.AvgPrice,
		&analytics.CurrentPrice,
		&analytics.RecordCount,
	)
	if err != nil {
		return nil, fmt.Errorf("scan analytics: %w", err)
	}

	analytics.LowestEver = analytics.MinPrice
	return &analytics, nil
}

// GetLowestPrices 获取历史最低价游戏列表
func (r *AnalyticsRepository) GetLowestPrices(ctx context.Context, limit int) ([]*PriceAnalytics, error) {
	query := `
		SELECT
			game_id,
			min(price) as min_price,
			max(price) as max_price,
			avg(price) as avg_price,
			argMax(price, recorded_at) as current_price,
			count() as record_count
		FROM price_history
		WHERE price > 0
		GROUP BY game_id
		HAVING current_price <= min_price * 1.1
		ORDER BY (max_price - current_price) / max_price DESC
		LIMIT ?
	`

	rows, err := r.client.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query lowest prices: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var results []*PriceAnalytics
	for rows.Next() {
		var analytics PriceAnalytics
		if err := rows.Scan(
			&analytics.GameID,
			&analytics.MinPrice,
			&analytics.MaxPrice,
			&analytics.AvgPrice,
			&analytics.CurrentPrice,
			&analytics.RecordCount,
		); err != nil {
			return nil, fmt.Errorf("scan analytics: %w", err)
		}
		analytics.LowestEver = analytics.MinPrice
		results = append(results, &analytics)
	}

	return results, rows.Err()
}

// GetPriceTrend 获取价格趋势（按日聚合）
func (r *AnalyticsRepository) GetPriceTrend(ctx context.Context, gameID string, days int) ([]map[string]interface{}, error) {
	query := `
		SELECT
			toDate(recorded_at) as date,
			min(price) as min_price,
			max(price) as max_price,
			avg(price) as avg_price
		FROM price_history
		WHERE game_id = ? AND recorded_at >= now() - INTERVAL ? DAY
		GROUP BY date
		ORDER BY date
	`

	rows, err := r.client.Query(ctx, query, gameID, days)
	if err != nil {
		return nil, fmt.Errorf("query price trend: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var results []map[string]interface{}
	for rows.Next() {
		var date time.Time
		var minPrice, maxPrice, avgPrice float64
		if err := rows.Scan(&date, &minPrice, &maxPrice, &avgPrice); err != nil {
			return nil, fmt.Errorf("scan trend: %w", err)
		}
		results = append(results, map[string]interface{}{
			"date":      date.Format("2006-01-02"),
			"min_price": minPrice,
			"max_price": maxPrice,
			"avg_price": avgPrice,
		})
	}

	return results, rows.Err()
}

// GetEventStats 获取事件统计
func (r *AnalyticsRepository) GetEventStats(ctx context.Context, gameID string, eventType string, days int) (int64, error) {
	query := `
		SELECT count()
		FROM game_events
		WHERE game_id = ? AND event_type = ? AND created_at >= now() - INTERVAL ? DAY
	`

	row := r.client.QueryRow(ctx, query, gameID, eventType, days)

	var count uint64
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("scan count: %w", err)
	}

	return int64(count), nil
}
