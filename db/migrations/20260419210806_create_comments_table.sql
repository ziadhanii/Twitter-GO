-- migrate:up
CREATE TABLE
    IF NOT EXISTS comments
(
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,

    post_id    BIGINT   NOT NULL,
    user_id    BIGINT   NOT NULL,

    content    LONGTEXT NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
UPDATE CURRENT_TIMESTAMP,

    -- Indexes
    INDEX      idx_comments_post_id(post_id),
    INDEX      idx_comments_user_id(user_id),

    -- Foreign Keys
    CONSTRAINT fk_comments_post
        FOREIGN KEY
            (post_id)
            REFERENCES posts
                (id)
            ON
                DELETE CASCADE,

    CONSTRAINT fk_comments_user
        FOREIGN KEY
            (user_id)
            REFERENCES users
                (id)
            ON
                DELETE CASCADE
);

-- migrate:down
DROP TABLE IF EXISTS comments;