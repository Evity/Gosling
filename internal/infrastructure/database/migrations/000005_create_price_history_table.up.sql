-- 000005_create_price_history_table.up.sql
-- 游戏价格历史表（用于价格追踪功能，大数据量建议用 ClickHouse）
CREATE TABLE IF NOT EXISTS game_price_history (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    game_id BIGINT UNSIGNED NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    original_price DECIMAL(10, 2),
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    discount_percent TINYINT UNSIGNED DEFAULT 0,
    source VARCHAR(50) DEFAULT 'steam' COMMENT 'steam, epic, gog, etc.',
    recorded_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    INDEX idx_price_history_game_id (game_id),
    INDEX idx_price_history_recorded_at (recorded_at),
    INDEX idx_price_history_source (source),
    INDEX idx_price_history_game_time (game_id, recorded_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 价格提醒表
CREATE TABLE IF NOT EXISTS price_alerts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    game_id BIGINT UNSIGNED NOT NULL,
    target_price DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    is_active BOOLEAN DEFAULT TRUE,
    notified_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_price_alerts_unique (user_id, game_id),
    INDEX idx_price_alerts_active (is_active),
    INDEX idx_price_alerts_game_price (game_id, target_price)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
