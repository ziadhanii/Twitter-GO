-- migrate:up
CREATE TABLE users
(
    id BIGINT
    AUTO_INCREMENT PRIMARY KEY,
    
    email VARCHAR
    (255) NOT NULL UNIQUE,
    username VARCHAR
    (100) NOT NULL UNIQUE,
    password VARCHAR
    (255) NOT NULL,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON
    UPDATE CURRENT_TIMESTAMP,

    INDEX idx_users_email (email),
    INDEX idx_users_username (username)
    );

    -- migrate:down
    DROP TABLE users;