-- Table: user (avoid reserved word 'user')
CREATE TABLE IF NOT EXISTS user (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(50),
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(50),
    deleted_at TIMESTAMP
);

-- Indexes (PRIMARY KEY already creates index on id, so no need for idx_user_id)
CREATE INDEX IF NOT EXISTS idx_user_email ON user(email) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_user_deleted_at ON user(deleted_at);
CREATE INDEX IF NOT EXISTS idx_user_created_at ON user(created_at);
