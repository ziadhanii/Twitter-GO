-- migrate:up
CREATE TABLE
    IF NOT EXISTS refresh_tokens
(
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT       NOT NULL,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP    NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
        UPDATE CURRENT_TIMESTAMP,


    INDEX idx_refresh_tokens_user_id (user_id),
    UNIQUE KEY unique_token_hash (token_hash),

    -- foreign key
    CONSTRAINT fk_refresh_tokens_user
        FOREIGN KEY
            (user_id)
            REFERENCES users
                (id)
            ON
                DELETE CASCADE
);

-- migrate:down
DROP TABLE IF EXISTS refresh_tokens;