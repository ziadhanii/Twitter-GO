-- migrate:up
CREATE TABLE
    IF NOT EXISTS posts
(
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,

    user_id    BIGINT       NOT NULL,

    title      VARCHAR(250) NOT NULL,
    content    LONGTEXT     NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
        UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
                            NULL,

    INDEX idx_posts_user_id
        (user_id),

    CONSTRAINT fk_posts_user
        FOREIGN KEY
            (user_id)
            REFERENCES users
                (id)
            ON
                DELETE CASCADE
);

-- migrate:down
DROP TABLE IF EXISTS posts;