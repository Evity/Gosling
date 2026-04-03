-- 000003_create_reviews_table.up.sql
-- 游戏评测表
CREATE TABLE IF NOT EXISTS reviews (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL UNIQUE,
    user_id BIGINT UNSIGNED NOT NULL,
    game_id BIGINT UNSIGNED NOT NULL,
    rating TINYINT UNSIGNED NOT NULL COMMENT '1-10 评分',
    title VARCHAR(200),
    content TEXT NOT NULL,
    playtime_hours INT UNSIGNED DEFAULT 0 COMMENT '游玩时长（小时）',
    is_recommended BOOLEAN NOT NULL COMMENT '是否推荐',
    helpful_count INT UNSIGNED DEFAULT 0,
    unhelpful_count INT UNSIGNED DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1 COMMENT '1:published, 0:draft, -1:deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_reviews_user_game (user_id, game_id),
    INDEX idx_reviews_game_id (game_id),
    INDEX idx_reviews_rating (rating),
    INDEX idx_reviews_recommended (is_recommended),
    INDEX idx_reviews_helpful (helpful_count),
    INDEX idx_reviews_status (status),
    INDEX idx_reviews_created_at (created_at),
    FULLTEXT INDEX ft_reviews_content (title, content)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 评测点赞记录表
CREATE TABLE IF NOT EXISTS review_votes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    review_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    is_helpful BOOLEAN NOT NULL COMMENT 'true:helpful, false:unhelpful',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE INDEX idx_review_votes_unique (review_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
