package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"GList/internal/infrastructure/database"
)

// UserModel 用户数据库模型
type UserModel struct {
	ID           int64          `db:"id"`
	UUID         string         `db:"uuid"`
	Username     string         `db:"username"`
	Email        string         `db:"email"`
	PasswordHash string         `db:"password_hash"`
	Nickname     sql.NullString `db:"nickname"`
	AvatarURL    sql.NullString `db:"avatar_url"`
	Status       int8           `db:"status"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}

// User 用户实体（简化版，后续可扩展为领域聚合）
type User struct {
	ID           int64
	UUID         string
	Username     string
	Email        string
	PasswordHash string
	Nickname     string
	AvatarURL    string
	Status       int8
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserRepository 用户仓储接口
type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByUUID(ctx context.Context, uuid string) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
	Exists(ctx context.Context, username, email string) (bool, error)
}

// MySQLUserRepository MySQL 用户仓储实现
type MySQLUserRepository struct {
	db *database.MySQLClient
}

// NewMySQLUserRepository 创建 MySQL 用户仓储
func NewMySQLUserRepository(db *database.MySQLClient) UserRepository {
	return &MySQLUserRepository{db: db}
}

// FindByID 根据 ID 查找用户
func (r *MySQLUserRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, uuid, username, email, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE id = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanUser(row)
}

// FindByUUID 根据 UUID 查找用户
func (r *MySQLUserRepository) FindByUUID(ctx context.Context, uuid string) (*User, error) {
	query := `
		SELECT id, uuid, username, email, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE uuid = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, uuid)
	return r.scanUser(row)
}

// FindByUsername 根据用户名查找用户
func (r *MySQLUserRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	query := `
		SELECT id, uuid, username, email, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE username = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, username)
	return r.scanUser(row)
}

// FindByEmail 根据邮箱查找用户
func (r *MySQLUserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, uuid, username, email, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE email = ? AND status >= 0
	`

	row := r.db.QueryRowContext(ctx, query, email)
	return r.scanUser(row)
}

// Create 创建用户
func (r *MySQLUserRepository) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (uuid, username, email, password_hash, nickname, avatar_url, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query,
		user.UUID, user.Username, user.Email, user.PasswordHash,
		nullString(user.Nickname), nullString(user.AvatarURL), user.Status,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}

	user.ID = id
	return nil
}

// Update 更新用户
func (r *MySQLUserRepository) Update(ctx context.Context, user *User) error {
	query := `
		UPDATE users
		SET username = ?, email = ?, password_hash = ?, nickname = ?, avatar_url = ?, status = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query,
		user.Username, user.Email, user.PasswordHash,
		nullString(user.Nickname), nullString(user.AvatarURL), user.Status,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	return nil
}

// Delete 删除用户（软删除）
func (r *MySQLUserRepository) Delete(ctx context.Context, id int64) error {
	query := `UPDATE users SET status = -1, updated_at = NOW() WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// Exists 检查用户名或邮箱是否已存在
func (r *MySQLUserRepository) Exists(ctx context.Context, username, email string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE (username = ? OR email = ?) AND status >= 0`
	
	var count int
	err := r.db.QueryRowContext(ctx, query, username, email).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *MySQLUserRepository) scanUser(row *sql.Row) (*User, error) {
	var m UserModel
	err := row.Scan(
		&m.ID, &m.UUID, &m.Username, &m.Email, &m.PasswordHash,
		&m.Nickname, &m.AvatarURL, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}

	return &User{
		ID:           m.ID,
		UUID:         m.UUID,
		Username:     m.Username,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Nickname:     m.Nickname.String,
		AvatarURL:    m.AvatarURL.String,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}, nil
}
