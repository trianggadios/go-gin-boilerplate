-- Drop indexes (indexes are automatically dropped when table is dropped, but explicit for clarity)
DROP INDEX IF EXISTS idx_user_created_at;
DROP INDEX IF EXISTS idx_user_deleted_at;
DROP INDEX IF EXISTS idx_user_email;

-- Drop table
DROP TABLE IF EXISTS user;
