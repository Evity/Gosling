package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	valueObject "GList/internal/domain/value/game"
	"GList/internal/infrastructure/database"
)

// GameModel 游戏数据库模型
type GameModel struct {
	ID               int64           `db:"id"`
	SteamAppID       string          `db:"steam_app_id"`
	Name             string          `db:"name"`
	Description      sql.NullString  `db:"description"`
	ShortDescription sql.NullString  `db:"short_description"`
	ReleaseDate      sql.NullTime    `db:"release_date"`
	Developer        sql.NullString  `db:"developer"`
	Publisher        sql.NullString  `db:"publisher"`
	HeaderImage      sql.NullString  `db:"header_image"`
	MetacriticScore  sql.NullInt32   `db:"metacritic_score"`
	OpenCriticScore  sql.NullInt32   `db:"opencritic_score"`
	CurrentPrice     sql.NullFloat64 `db:"current_price"`
	CurrentCurrency  sql.NullString  `db:"current_currency"`
	IsFree           bool            `db:"is_free"`
	Status           int8            `db:"status"`
	CreatedAt        time.Time       `db:"created_at"`
	UpdatedAt        time.Time       `db:"updated_at"`
}

// MySQLGameRepository MySQL 游戏仓储实现
type MySQLGameRepository struct {
	db *database.MySQLClient
}

// NewMySQLGameRepository 创建 MySQL 游戏仓储
func NewMySQLGameRepository(db *database.MySQLClient) repo.GameRepository {
	return &MySQLGameRepository{db: db}
}

// FindByID 根据 ID（Steam App ID）查找游戏
func (r *MySQLGameRepository) FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error) {
	query := `
		SELECT id, steam_app_id, name, description, short_description, release_date,
		       developer, publisher, header_image, metacritic_score, opencritic_score,
		       current_price, current_currency, is_free, status, created_at, updated_at
		FROM games
		WHERE steam_app_id = ? AND status = 1
	`

	row := r.db.QueryRowContext(ctx, query, id)

	var m GameModel
	err := row.Scan(
		&m.ID, &m.SteamAppID, &m.Name, &m.Description, &m.ShortDescription,
		&m.ReleaseDate, &m.Developer, &m.Publisher, &m.HeaderImage,
		&m.MetacriticScore, &m.OpenCriticScore, &m.CurrentPrice, &m.CurrentCurrency,
		&m.IsFree, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan game: %w", err)
	}

	// 获取游戏类型和标签
	genres, err := r.getGameGenres(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	tags, err := r.getGameTags(ctx, m.ID)
	if err != nil {
		return nil, err
	}

	return r.modelToAggregate(&m, genres, tags)
}

// FindByIDs 根据多个 ID 批量查找游戏
func (r *MySQLGameRepository) FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error) {
	if len(ids) == 0 {
		return []*gameAgg.GameAgg{}, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, steam_app_id, name, description, short_description, release_date,
		       developer, publisher, header_image, metacritic_score, opencritic_score,
		       current_price, current_currency, is_free, status, created_at, updated_at
		FROM games
		WHERE steam_app_id IN (%s) AND status = 1
	`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query games: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var games []*gameAgg.GameAgg
	for rows.Next() {
		var m GameModel
		err := rows.Scan(
			&m.ID, &m.SteamAppID, &m.Name, &m.Description, &m.ShortDescription,
			&m.ReleaseDate, &m.Developer, &m.Publisher, &m.HeaderImage,
			&m.MetacriticScore, &m.OpenCriticScore, &m.CurrentPrice, &m.CurrentCurrency,
			&m.IsFree, &m.Status, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan game: %w", err)
		}

		genres, gErr := r.getGameGenres(ctx, m.ID)
		if gErr != nil {
			continue
		}
		tags, tErr := r.getGameTags(ctx, m.ID)
		if tErr != nil {
			continue
		}

		game, err := r.modelToAggregate(&m, genres, tags)
		if err != nil {
			continue
		}
		games = append(games, game)
	}

	return games, rows.Err()
}

// Search 搜索游戏
func (r *MySQLGameRepository) Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error) {
	// 计算总数
	countQuery := `SELECT COUNT(*) FROM games WHERE status = 1 AND (name LIKE ? OR short_description LIKE ?)`
	searchTerm := "%" + query + "%"

	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, searchTerm, searchTerm).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count games: %w", err)
	}

	// 查询游戏
	searchQuery := `
		SELECT id, steam_app_id, name, description, short_description, release_date,
		       developer, publisher, header_image, metacritic_score, opencritic_score,
		       current_price, current_currency, is_free, status, created_at, updated_at
		FROM games
		WHERE status = 1 AND (name LIKE ? OR short_description LIKE ?)
		ORDER BY metacritic_score DESC, name ASC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, searchQuery, searchTerm, searchTerm, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("search games: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var games []*gameAgg.GameAgg
	for rows.Next() {
		var m GameModel
		err := rows.Scan(
			&m.ID, &m.SteamAppID, &m.Name, &m.Description, &m.ShortDescription,
			&m.ReleaseDate, &m.Developer, &m.Publisher, &m.HeaderImage,
			&m.MetacriticScore, &m.OpenCriticScore, &m.CurrentPrice, &m.CurrentCurrency,
			&m.IsFree, &m.Status, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			continue
		}

		genres, gErr := r.getGameGenres(ctx, m.ID)
		if gErr != nil {
			continue
		}
		tags, tErr := r.getGameTags(ctx, m.ID)
		if tErr != nil {
			continue
		}

		game, err := r.modelToAggregate(&m, genres, tags)
		if err != nil {
			continue
		}
		games = append(games, game)
	}

	return games, total, rows.Err()
}

// Save 保存游戏
func (r *MySQLGameRepository) Save(ctx context.Context, game *gameAgg.GameAgg) error {
	return r.db.WithTransaction(ctx, func(tx *sql.Tx) error {
		// 检查是否存在
		var existingID int64
		err := tx.QueryRowContext(ctx,
			"SELECT id FROM games WHERE steam_app_id = ?",
			game.ID(),
		).Scan(&existingID)

		if err == sql.ErrNoRows {
			// 插入新记录
			result, insertErr := tx.ExecContext(ctx, `
			INSERT INTO games (steam_app_id, name, description, release_date, developer, publisher,
			                   metacritic_score, opencritic_score, current_price, current_currency, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)
		`,
				game.ID(), game.Name(), game.Description(),
				nullTime(game.ReleaseDate()), game.Developer(), game.Publisher(),
				nullInt(game.MetacriticScore()), nullInt(game.OpenCriticScore()),
				nullFloat(game.CurrentPrice().GetPrice()),
				nullString(game.CurrentPrice().GetCurrency().Code()),
			)
			if insertErr != nil {
				return fmt.Errorf("insert game: %w", insertErr)
			}

			lastID, idErr := result.LastInsertId()
			if idErr != nil {
				return fmt.Errorf("get last insert id: %w", idErr)
			}
			existingID = lastID
		} else if err != nil {
			return fmt.Errorf("check existing: %w", err)
		} else {
			// 更新现有记录
			_, err = tx.ExecContext(ctx, `
				UPDATE games SET
					name = ?, description = ?, release_date = ?, developer = ?, publisher = ?,
					metacritic_score = ?, opencritic_score = ?, current_price = ?, current_currency = ?,
					updated_at = NOW()
				WHERE id = ?
			`,
				game.Name(), game.Description(),
				nullTime(game.ReleaseDate()), game.Developer(), game.Publisher(),
				nullInt(game.MetacriticScore()), nullInt(game.OpenCriticScore()),
				nullFloat(game.CurrentPrice().GetPrice()),
				nullString(game.CurrentPrice().GetCurrency().Code()),
				existingID,
			)
			if err != nil {
				return fmt.Errorf("update game: %w", err)
			}
		}

		// 更新类型
		if err := r.updateGameGenres(ctx, tx, existingID, game.Genres()); err != nil {
			return err
		}

		// 更新标签
		if err := r.updateGameTags(ctx, tx, existingID, game.Tags()); err != nil {
			return err
		}

		return nil
	})
}

// SaveAll 批量保存游戏
func (r *MySQLGameRepository) SaveAll(ctx context.Context, games []*gameAgg.GameAgg) error {
	for _, game := range games {
		if err := r.Save(ctx, game); err != nil {
			return err
		}
	}
	return nil
}

// Delete 删除游戏（软删除）
func (r *MySQLGameRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE games SET status = 0, updated_at = NOW() WHERE steam_app_id = ?",
		id,
	)
	return err
}

// Exists 检查游戏是否存在
func (r *MySQLGameRepository) Exists(ctx context.Context, id string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM games WHERE steam_app_id = ? AND status = 1",
		id,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// 辅助方法

func (r *MySQLGameRepository) getGameGenres(ctx context.Context, gameID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT genre FROM game_genres WHERE game_id = ?",
		gameID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var genres []string
	for rows.Next() {
		var genre string
		if err := rows.Scan(&genre); err != nil {
			continue
		}
		genres = append(genres, genre)
	}
	return genres, rows.Err()
}

func (r *MySQLGameRepository) getGameTags(ctx context.Context, gameID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT tag FROM game_tags WHERE game_id = ?",
		gameID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			continue
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func (r *MySQLGameRepository) updateGameGenres(ctx context.Context, tx *sql.Tx, gameID int64, genres []string) error {
	// 删除旧的类型
	_, err := tx.ExecContext(ctx, "DELETE FROM game_genres WHERE game_id = ?", gameID)
	if err != nil {
		return fmt.Errorf("delete genres: %w", err)
	}

	// 插入新的类型
	for _, genre := range genres {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO game_genres (game_id, genre) VALUES (?, ?)",
			gameID, genre,
		)
		if err != nil {
			return fmt.Errorf("insert genre: %w", err)
		}
	}
	return nil
}

func (r *MySQLGameRepository) updateGameTags(ctx context.Context, tx *sql.Tx, gameID int64, tags []string) error {
	// 删除旧的标签
	_, err := tx.ExecContext(ctx, "DELETE FROM game_tags WHERE game_id = ?", gameID)
	if err != nil {
		return fmt.Errorf("delete tags: %w", err)
	}

	// 插入新的标签
	for _, tag := range tags {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO game_tags (game_id, tag) VALUES (?, ?)",
			gameID, tag,
		)
		if err != nil {
			return fmt.Errorf("insert tag: %w", err)
		}
	}
	return nil
}

func (r *MySQLGameRepository) modelToAggregate(m *GameModel, genres, tags []string) (*gameAgg.GameAgg, error) {
	game, err := gameAgg.NewGameAgg(m.SteamAppID, m.Name)
	if err != nil {
		return nil, err
	}

	if m.Description.Valid {
		game.SetDescription(m.Description.String)
	}
	if m.Developer.Valid {
		game.SetDeveloper(m.Developer.String)
	}
	if m.Publisher.Valid {
		game.SetPublisher(m.Publisher.String)
	}
	if m.ReleaseDate.Valid {
		if err := game.SetReleaseDate(m.ReleaseDate.Time); err != nil {
			return nil, fmt.Errorf("set release date: %w", err)
		}
	}
	if m.MetacriticScore.Valid {
		if err := game.SetMetacriticScore(int(m.MetacriticScore.Int32)); err != nil {
			return nil, fmt.Errorf("set metacritic score: %w", err)
		}
	}
	if m.OpenCriticScore.Valid {
		if err := game.SetOpenCriticScore(int(m.OpenCriticScore.Int32)); err != nil {
			return nil, fmt.Errorf("set opencritic score: %w", err)
		}
	}

	game.SetGenres(genres)
	game.SetTags(tags)

	// 设置当前价格
	if m.CurrentPrice.Valid && m.CurrentCurrency.Valid {
		currency, currErr := valueObject.NewCurrency(m.CurrentCurrency.String)
		if currErr == nil {
			priceHistory, priceErr := valueObject.NewPriceHistory(m.CurrentPrice.Float64, currency)
			if priceErr == nil {
				if err := game.UpdatePrice(priceHistory); err != nil {
					return nil, fmt.Errorf("restore price: %w", err)
				}
			}
		}
	}

	return game, nil
}

// 辅助函数
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullInt(i int) sql.NullInt32 {
	if i == 0 {
		return sql.NullInt32{}
	}
	if i > 2147483647 || i < -2147483648 {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(i), Valid: true}
}

func nullFloat(f float64) sql.NullFloat64 {
	if f == 0 {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: f, Valid: true}
}

func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}
