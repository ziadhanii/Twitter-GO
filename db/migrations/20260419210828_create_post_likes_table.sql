-- migrate:up
CREATE TABLE
    IF NOT EXISTS post_likes
(
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,

    post_id    BIGINT NOT NULL,
    user_id    BIGINT NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
        UPDATE CURRENT_TIMESTAMP,

    -- prevent duplicate likes
    UNIQUE KEY unique_like (post_id, user_id
        ),

    -- indexes
    INDEX idx_post_likes_post_id
        (post_id),
    INDEX idx_post_likes_user_id
        (user_id),

    -- foreign keys
    CONSTRAINT fk_post_likes_post
        FOREIGN KEY
            (post_id)
            REFERENCES posts
                (id)
            ON
                DELETE CASCADE,

    CONSTRAINT fk_post_likes_user
        FOREIGN KEY
            (user_id)
            REFERENCES users
                (id)
            ON
                DELETE CASCADE
);

-- migrate:down
DROP TABLE IF EXISTS post_likes;