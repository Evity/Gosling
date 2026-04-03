-- 000002_create_games_table.up.sql
-- 游戏表（MySQL 作为主数据存储，ES 作为搜索索引）
CREATE TABLE IF NOT EXISTS games (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    steam_app_id VARCHAR(20) NOT NULL UNIQUE COMMENT 'Steam App ID',
    name VARCHAR(255) NOT NULL,
    description TEXT,
    short_description VARCHAR(500),
    release_date DATE,
    developer VARCHAR(255),
    publisher VARCHAR(255),
    header_image VARCHAR(500),
    metacritic_score TINYINT UNSIGNED,
    opencritic_score TINYINT UNSIGNED,
    current_price DECIMAL(10, 2),
    current_currency VARCHAR(3) DEFAULT 'USD',
    is_free BOOLEAN DEFAULT FALSE,
    status TINYINT NOT NULL DEFAULT 1 COMMENT '1:active, 0:inactive',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_games_name (name),
    INDEX idx_games_developer (developer),
    INDEX idx_games_publisher (publisher),
    INDEX idx_games_release_date (release_date),
    INDEX idx_games_metacritic (metacritic_score),
    INDEX idx_games_price (current_price),
    INDEX idx_games_status (status),
    FULLTEXT INDEX ft_games_name_desc (name, short_description)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 游戏类型表
CREATE TABLE IF NOT EXISTS game_genres (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    game_id BIGINT UNSIGNED NOT NULL,
    genre VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_game_genres_unique (game_id, genre),
    INDEX idx_game_genres_genre (genre)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 游戏标签表
CREATE TABLE IF NOT EXISTS game_tags (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    game_id BIGINT UNSIGNED NOT NULL,
    tag VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_game_tags_unique (game_id, tag),
    INDEX idx_game_tags_tag (tag)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
