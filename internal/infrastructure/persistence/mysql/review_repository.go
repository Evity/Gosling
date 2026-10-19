package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"GList/internal/infrastructure/database"
)

// ReviewModel 评测数据库模型
type ReviewModel struct {
	ID             int64          `db:"id"`
	UUID           string         `db:"uuid"`
	UserID         int64          `db:"user_id"`
	GameID         int64          `db:"game_id"`
	Rating         int8           `db:"rating"`
	Title          sql.NullString `db:"title"`
	Content        string         `db:"content"`
	PlaytimeHours  int            `db:"playtime_hours"`
	IsRecommended  bool           `db:"is_recommended"`
	HelpfulCount   int            `db:"helpful_count"`
	UnhelpfulCount int            `db:"unhelpful_count"`
	Status         int8           `db:"status"`
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}

// Review 评测实体
type Review struct {
	ID             int64
	UUID           string
	UserID         int64
	GameID         int64
	Rating         int8
	Title          string
	Content        string
	PlaytimeHours  int
	IsRecommended  bool
	HelpfulCount   int
	UnhelpfulCount int
	Status         int8
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ReviewRepository 评测仓储接口
type ReviewRepository interface {
	FindByID(ctx context.Context, id int64) (*Review, error)
	FindByUUID(ctx context.Context, uuid string) (*Review, error)
	FindByGameID(ctx context.Context, gameID int64, limit, offset int) ([]*Review, int64, error)
	FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]*Review, int64, error)
	FindByUserAndGame(ctx context.Context, userID, gameID int64) (*Review, error)
	Create(ctx context.Context, review *Review) error
	Update(ctx context.Context, review *Review) error
	Delete(ctx context.Context, id int64) error
	Vote(ctx context.Context, reviewID, userID int64, isHelpful bool) error
	GetUserVote(ctx context.Context, reviewID, userID int64) (*bool, error)
	GetAverageRating(ctx context.Context, gameID int64) (float64, int64, error)
}

// MySQLReviewRepository MySQL 评测仓储实现
type MySQLReviewRepository struct {
	db *database.MySQLClient
}

// NewMySQLReviewRepository 创建 MySQL 评测仓储
func NewMySQLReviewRepository(db *database.MySQLClient) ReviewRepository {
	return &MySQLReviewRepository{db: db}
}

// FindByID 根据 ID 查找评测
func (r *MySQLReviewRepository) FindByID(ctx context.Context, id int64) (*Review, error) {
	query := `
		SELECT id, uuid, user_id, game_id, rating, title, content, playtime_hours,
		       is_recommended, helpful_count, unhelpful_count, status, created_at, updated_at
		FROM reviews
		WHERE id = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanReview(row)
}

// FindByUUID 根据 UUID 查找评测
func (r *MySQLReviewRepository) FindByUUID(ctx context.Context, uuid string) (*Review, error) {
	query := `
		SELECT id, uuid, user_id, game_id, rating, title, content, playtime_hours,
		       is_recommended, helpful_count, unhelpful_count, status, created_at, updated_at
		FROM reviews
		WHERE uuid = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, uuid)
	return r.scanReview(row)
}

// FindByGameID 根据游戏 ID 查找评测
func (r *MySQLReviewRepository) FindByGameID(ctx context.Context, gameID int64, limit, offset int) ([]*Review, int64, error) { //nolint:dupl // 与 FindByUserID 结构相似
	// 计算总数
	countQuery := `SELECT COUNT(*) FROM reviews WHERE game_id = ? AND status = 1`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, gameID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reviews: %w", err)
	}

	// 查询评测
	query := `
		SELECT id, uuid, user_id, game_id, rating, title, content, playtime_hours,
		       is_recommended, helpful_count, unhelpful_count, status, created_at, updated_at
		FROM reviews
		WHERE game_id = ? AND status = 1
		ORDER BY helpful_count DESC, created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, gameID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query reviews: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	reviews, err := r.scanReviews(rows)
	if err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// FindByUserID 根据用户 ID 查找评测
func (r *MySQLReviewRepository) FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]*Review, int64, error) { //nolint:dupl // 与 FindByGameID 结构相似
	// 计算总数
	countQuery := `SELECT COUNT(*) FROM reviews WHERE user_id = ? AND status >= 0`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reviews: %w", err)
	}

	// 查询评测
	query := `
		SELECT id, uuid, user_id, game_id, rating, title, content, playtime_hours,
		       is_recommended, helpful_count, unhelpful_count, status, created_at, updated_at
		FROM reviews
		WHERE user_id = ? AND status >= 0
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query reviews: %w", err)
	}
	defer rows.Close() //nolint:errcheck // best-effort cleanup

	reviews, err := r.scanReviews(rows)
	if err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// FindByUserAndGame 根据用户和游戏查找评测
func (r *MySQLReviewRepository) FindByUserAndGame(ctx context.Context, userID, gameID int64) (*Review, error) {
	query := `
		SELECT id, uuid, user_id, game_id, rating, title, content, playtime_hours,
		       is_recommended, helpful_count, unhelpful_count, status, created_at, updated_at
		FROM reviews
		WHERE user_id = ? AND game_id = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, userID, gameID)
	return r.scanReview(row)
}

// Create 创建评测
func (r *MySQLReviewRepository) Create(ctx context.Context, review *Review) error {
	query := `
		INSERT INTO reviews (uuid, user_id, game_id, rating, title, content, playtime_hours, is_recommended, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query,
		review.UUID, review.UserID, review.GameID, review.Rating,
		nullString(review.Title), review.Content, review.PlaytimeHours,
		review.IsRecommended, review.Status,
	)
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}

	review.ID = id
	return nil
}

// Update 更新评测
func (r *MySQLReviewRepository) Update(ctx context.Context, review *Review) error {
	query := `
		UPDATE reviews
		SET rating = ?, title = ?, content = ?, playtime_hours = ?, is_recommended = ?, status = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query,
		review.Rating, nullString(review.Title), review.Content,
		review.PlaytimeHours, review.IsRecommended, review.Status,
		review.ID,
	)
	if err != nil {
		return fmt.Errorf("update review: %w", err)
	}

	return nil
}

// Delete 删除评测（软删除）
func (r *MySQLReviewRepository) Delete(ctx context.Context, id int64) error {
	query := `UPDATE reviews SET status = -1, updated_at = NOW() WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// Vote 对评测投票
func (r *MySQLReviewRepository) Vote(ctx context.Context, reviewID, userID int64, isHelpful bool) error {
	return r.db.WithTransaction(ctx, func(tx *sql.Tx) error {
		// 检查是否已投票
		var existingVote sql.NullBool
		err := tx.QueryRowContext(ctx,
			"SELECT is_helpful FROM review_votes WHERE review_id = ? AND user_id = ?",
			reviewID, userID,
		).Scan(&existingVote)

		if err == sql.ErrNoRows {
			// 新投票
			_, err = tx.ExecContext(ctx,
				"INSERT INTO review_votes (review_id, user_id, is_helpful) VALUES (?, ?, ?)",
				reviewID, userID, isHelpful,
			)
			if err != nil {
				return fmt.Errorf("insert vote: %w", err)
			}

			// 更新计数
			if isHelpful {
				_, err = tx.ExecContext(ctx,
					"UPDATE reviews SET helpful_count = helpful_count + 1 WHERE id = ?",
					reviewID,
				)
			} else {
				_, err = tx.ExecContext(ctx,
					"UPDATE reviews SET unhelpful_count = unhelpful_count + 1 WHERE id = ?",
					reviewID,
				)
			}
			return err
		} else if err != nil {
			return fmt.Errorf("check vote: %w", err)
		}

		// 已存在投票，更新
		if existingVote.Bool == isHelpful {
			return nil // 相同投票，无需更新
		}

		_, err = tx.ExecContext(ctx,
			"UPDATE review_votes SET is_helpful = ? WHERE review_id = ? AND user_id = ?",
			isHelpful, reviewID, userID,
		)
		if err != nil {
			return fmt.Errorf("update vote: %w", err)
		}

		// 更新计数
		if isHelpful {
			_, err = tx.ExecContext(ctx,
				"UPDATE reviews SET helpful_count = helpful_count + 1, unhelpful_count = unhelpful_count - 1 WHERE id = ?",
				reviewID,
			)
		} else {
			_, err = tx.ExecContext(ctx,
				"UPDATE reviews SET helpful_count = helpful_count - 1, unhelpful_count = unhelpful_count + 1 WHERE id = ?",
				reviewID,
			)
		}
		return err
	})
}

// GetUserVote 获取用户对评测的投票
func (r *MySQLReviewRepository) GetUserVote(ctx context.Context, reviewID, userID int64) (*bool, error) {
	var isHelpful sql.NullBool
	err := r.db.QueryRowContext(ctx,
		"SELECT is_helpful FROM review_votes WHERE review_id = ? AND user_id = ?",
		reviewID, userID,
	).Scan(&isHelpful)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &isHelpful.Bool, nil
}

// GetAverageRating 获取游戏的平均评分
func (r *MySQLReviewRepository) GetAverageRating(ctx context.Context, gameID int64) (float64, int64, error) {
	var avgRating sql.NullFloat64
	var count int64

	err := r.db.QueryRowContext(ctx,
		"SELECT AVG(rating), COUNT(*) FROM reviews WHERE game_id = ? AND status = 1",
		gameID,
	).Scan(&avgRating, &count)

	if err != nil {
		return 0, 0, err
	}

	if !avgRating.Valid {
		return 0, 0, nil
	}

	return avgRating.Float64, count, nil
}

func (r *MySQLReviewRepository) scanReview(row *sql.Row) (*Review, error) {
	var m ReviewModel
	err := row.Scan(
		&m.ID, &m.UUID, &m.UserID, &m.GameID, &m.Rating, &m.Title, &m.Content,
		&m.PlaytimeHours, &m.IsRecommended, &m.HelpfulCount, &m.UnhelpfulCount,
		&m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan review: %w", err)
	}

	return &Review{
		ID:             m.ID,
		UUID:           m.UUID,
		UserID:         m.UserID,
		GameID:         m.GameID,
		Rating:         m.Rating,
		Title:          m.Title.String,
		Content:        m.Content,
		PlaytimeHours:  m.PlaytimeHours,
		IsRecommended:  m.IsRecommended,
		HelpfulCount:   m.HelpfulCount,
		UnhelpfulCount: m.UnhelpfulCount,
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}, nil
}

func (r *MySQLReviewRepository) scanReviews(rows *sql.Rows) ([]*Review, error) {
	var reviews []*Review
	for rows.Next() {
		var m ReviewModel
		err := rows.Scan(
			&m.ID, &m.UUID, &m.UserID, &m.GameID, &m.Rating, &m.Title, &m.Content,
			&m.PlaytimeHours, &m.IsRecommended, &m.HelpfulCount, &m.UnhelpfulCount,
			&m.Status, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}

		reviews = append(reviews, &Review{
			ID:             m.ID,
			UUID:           m.UUID,
			UserID:         m.UserID,
			GameID:         m.GameID,
			Rating:         m.Rating,
			Title:          m.Title.String,
			Content:        m.Content,
			PlaytimeHours:  m.PlaytimeHours,
			IsRecommended:  m.IsRecommended,
			HelpfulCount:   m.HelpfulCount,
			UnhelpfulCount: m.UnhelpfulCount,
			Status:         m.Status,
			CreatedAt:      m.CreatedAt,
			UpdatedAt:      m.UpdatedAt,
		})
	}

	return reviews, rows.Err()
}
