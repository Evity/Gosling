-- 000004_create_collections_table.up.sql
-- 用户游戏收藏表
CREATE TABLE IF NOT EXISTS user_game_collections (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    game_id BIGINT UNSIGNED NOT NULL,
    collection_type TINYINT NOT NULL DEFAULT 1 COMMENT '1:wishlist, 2:owned, 3:playing, 4:completed',
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_collections_user_game_type (user_id, game_id, collection_type),
    INDEX idx_collections_user_id (user_id),
    INDEX idx_collections_game_id (game_id),
    INDEX idx_collections_type (collection_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 用户游玩记录表
CREATE TABLE IF NOT EXISTS user_game_playtime (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    game_id BIGINT UNSIGNED NOT NULL,
    total_minutes INT UNSIGNED DEFAULT 0,
    last_played_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_playtime_user_game (user_id, game_id),
    INDEX idx_playtime_user_id (user_id),
    INDEX idx_playtime_last_played (last_played_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
