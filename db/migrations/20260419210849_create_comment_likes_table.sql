-- migrate:up
CREATE TABLE
    IF NOT EXISTS comment_likes
(
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,

    comment_id BIGINT NOT NULL,
    user_id    BIGINT NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
UPDATE CURRENT_TIMESTAMP,

    -- prevent duplicate likes
    UNIQUE KEY unique_comment_like (comment_id, user_id
        ),

    -- indexes
    INDEX      idx_comment_likes_comment_id(comment_id),
    INDEX      idx_comment_likes_user_id(user_id),

    -- foreign keys
    CONSTRAINT fk_comment_likes_comment
        FOREIGN KEY
            (comment_id)
            REFERENCES comments
                (id)
            ON
                DELETE CASCADE,

    CONSTRAINT fk_comment_likes_user
        FOREIGN KEY
            (user_id)
            REFERENCES users
                (id)
            ON
                DELETE CASCADE
);

-- migrate:down
DROP TABLE IF EXISTS comment_likes;