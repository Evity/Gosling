package database

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrator 数据库迁移管理器
type Migrator struct {
	db      *sql.DB
	migrate *migrate.Migrate
}

// NewMigrator 创建迁移管理器
func NewMigrator(db *sql.DB, dbName string) (*Migrator, error) {
	// 创建文件系统源
	sourceDriver, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("create source driver: %w", err)
	}

	// 创建数据库驱动
	dbDriver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return nil, fmt.Errorf("create db driver: %w", err)
	}

	// 创建迁移实例
	m, err := migrate.NewWithInstance("iofs", sourceDriver, dbName, dbDriver)
	if err != nil {
		return nil, fmt.Errorf("create migrate instance: %w", err)
	}

	return &Migrator{
		db:      db,
		migrate: m,
	}, nil
}

// Up 执行所有待执行的迁移
func (m *Migrator) Up() error {
	err := m.migrate.Up()
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

// Down 回滚最后一次迁移
func (m *Migrator) Down() error {
	err := m.migrate.Steps(-1)
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate down: %w", err)
	}
	return nil
}

// DownAll 回滚所有迁移
func (m *Migrator) DownAll() error {
	err := m.migrate.Down()
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate down all: %w", err)
	}
	return nil
}

// Version 获取当前迁移版本
func (m *Migrator) Version() (uint, bool, error) {
	return m.migrate.Version()
}

// Steps 执行指定步数的迁移（正数向上，负数向下）
func (m *Migrator) Steps(n int) error {
	err := m.migrate.Steps(n)
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate steps: %w", err)
	}
	return nil
}

// Force 强制设置版本（用于修复错误状态）
func (m *Migrator) Force(version int) error {
	return m.migrate.Force(version)
}

// Close 关闭迁移器
func (m *Migrator) Close() error {
	sourceErr, dbErr := m.migrate.Close()
	if sourceErr != nil {
		return fmt.Errorf("close source: %w", sourceErr)
	}
	if dbErr != nil {
		return fmt.Errorf("close db: %w", dbErr)
	}
	return nil
}
