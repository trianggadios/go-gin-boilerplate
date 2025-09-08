# Database Migration

This directory contains database migration files that define the schema changes for the application. Migrations ensure that database schemas can be versioned, applied consistently across environments, and rolled back if necessary.

## Features

- **Versioned Migrations**: Sequential numbering for ordered migration execution
- **Up/Down Scripts**: Forward and rollback migrations for each change
- **Environment Consistency**: Same schema structure across development, staging, and production
- **Rollback Support**: Ability to undo migrations if needed
- **Team Collaboration**: Shared database schema changes across team members

## Migration File Structure

```
database/migration/
|__ README.md                   # This documentation
|__ 000001_user.up.sql          # Create user table (forward migration)
|__ 000001_user.down.sql        # Drop user table (rollback migration)
|__ 000002_product.up.sql       # Next migration (example)
|__ 000002_product.down.sql     # Rollback for product table (example)
```

## Naming Convention

Migration files follow a strict naming convention:

```
{version}_{description}.{direction}.sql

Where:
- version: 6-digit sequential number (000001, 000002, etc.)
- description: Brief description of the migration (snake_case)
- direction: "up" for forward migration, "down" for rollback
- extension: Always ".sql"
```

**Examples:**
- `000001_user.up.sql` - Create user table
- `000001_user.down.sql` - Drop user table
- `000002_add_user_indexes.up.sql` - Add indexes to user table
- `000002_add_user_indexes.down.sql` - Remove indexes from user table

## Current Migrations

### 000001_user (User Table)

**Purpose**: Creates the main user table with standard audit fields and soft delete support.

**Up Migration (`000001_user.up.sql`)**:
```sql
-- Table: user
CREATE TABLE IF NOT EXISTS user (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100),
    email VARCHAR(50),
    created_at TIMESTAMP,
    created_by VARCHAR(50),
    updated_at TIMESTAMP,
    updated_by VARCHAR(50),
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_id ON user(id);
```

**Down Migration (`000001_user.down.sql`)**:
```sql
DROP TABLE IF EXISTS user;
DROP INDEX IF EXISTS idx_user_id;
```

## Migration Best Practices

### 1. Always Create Both Up and Down Scripts

Every migration should have both forward and rollback scripts:

```sql
-- 000003_add_user_phone.up.sql
ALTER TABLE user ADD COLUMN phone VARCHAR(20);
CREATE INDEX idx_user_phone ON user(phone);

-- 000003_add_user_phone.down.sql
DROP INDEX IF EXISTS idx_user_phone;
ALTER TABLE user DROP COLUMN IF EXISTS phone;
```

### 2. Use IF EXISTS/IF NOT EXISTS

Always use conditional statements to make migrations idempotent:

```sql
-- Safe table creation
CREATE TABLE IF NOT EXISTS product (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

-- Safe column addition
ALTER TABLE user ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'active';

-- Safe index creation
CREATE INDEX IF NOT EXISTS idx_user_email ON user(email);
```

### 3. Handle Data Migration Safely

When migrating data, consider existing records:

```sql
-- 000004_normalize_user_status.up.sql
-- Add new status column
ALTER TABLE user ADD COLUMN IF NOT EXISTS status VARCHAR(20) DEFAULT 'active';

-- Migrate existing data
UPDATE user SET status = 'active' WHERE status IS NULL;

-- Make column not null after data migration
ALTER TABLE user ALTER COLUMN status SET NOT NULL;
```

### 4. Sequential Versioning

Always use the next sequential number:

```
000001_user.up.sql            First migration
000002_product.up.sql         Second migration  
000003_user_product.up.sql    Third migration
000005_orders.up.sql          Skip numbers - BAD
```

### 5. Descriptive Names

Use clear, descriptive names for migrations:

```
000001_user.up.sql                     Good
000002_add_user_email_index.up.sql     Very descriptive
000003_fix.up.sql                      Too vague
000004_stuff.up.sql                    Not descriptive
```

## Common Migration Patterns

### Creating Tables

```sql
-- 000001_create_users.up.sql
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Add indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- 000001_create_users.down.sql
DROP TABLE IF EXISTS users;
```

### Adding Columns

```sql
-- 000002_add_user_profile_fields.up.sql
ALTER TABLE users ADD COLUMN IF NOT EXISTS first_name VARCHAR(50);
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_name VARCHAR(50);
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone VARCHAR(20);
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT;

-- 000002_add_user_profile_fields.down.sql
ALTER TABLE users DROP COLUMN IF EXISTS avatar_url;
ALTER TABLE users DROP COLUMN IF EXISTS phone;
ALTER TABLE users DROP COLUMN IF EXISTS last_name;
ALTER TABLE users DROP COLUMN IF EXISTS first_name;
```

### Creating Relationships

```sql
-- 000003_create_orders.up.sql
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    total DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

-- 000003_create_orders.down.sql
DROP TABLE IF EXISTS orders;
```

### Modifying Columns

```sql
-- 000004_modify_user_email_length.up.sql
-- Increase email column length
ALTER TABLE users ALTER COLUMN email TYPE VARCHAR(320);

-- 000004_modify_user_email_length.down.sql
-- Revert email column length (be careful with data truncation)
ALTER TABLE users ALTER COLUMN email TYPE VARCHAR(255);
```

### Adding Constraints

```sql
-- 000005_add_user_constraints.up.sql
-- Add check constraints
ALTER TABLE users ADD CONSTRAINT chk_email_format 
    CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');

ALTER TABLE users ADD CONSTRAINT chk_name_length 
    CHECK (length(name) >= 2);

-- 000005_add_user_constraints.down.sql
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_name_length;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_email_format;
```

## Running Migrations

Migrations are typically run using migration tools. Common tools include:

### golang-migrate

```bash
# Install golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path database/migration -database "postgres://user:pass@localhost/dbname?sslmode=disable" up

# Rollback migrations
migrate -path database/migration -database "postgres://user:pass@localhost/dbname?sslmode=disable" down 1

# Check migration status
migrate -path database/migration -database "postgres://user:pass@localhost/dbname?sslmode=disable" version
```

### Using Make Commands

Create a Makefile for common migration tasks:

```makefile
# Makefile
DB_URL := postgres://user:pass@localhost/dbname?sslmode=disable
MIGRATION_PATH := database/migration

.PHONY: migrate-up migrate-down migrate-create migrate-status

migrate-up:
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" up

migrate-down:
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" down 1

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir $(MIGRATION_PATH) -seq $$name

migrate-status:
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" version
```

## Data Migration Examples

### Migrating Existing Data

```sql
-- 000006_split_user_name.up.sql
-- Add new columns
ALTER TABLE users ADD COLUMN IF NOT EXISTS first_name VARCHAR(50);
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_name VARCHAR(50);

-- Migrate existing data (assuming name format is "First Last")
UPDATE users 
SET 
    first_name = split_part(name, ' ', 1),
    last_name = CASE 
        WHEN strpos(name, ' ') > 0 THEN substring(name from strpos(name, ' ') + 1)
        ELSE ''
    END
WHERE first_name IS NULL OR last_name IS NULL;

-- 000006_split_user_name.down.sql
-- Restore original name column from split names
UPDATE users 
SET name = CONCAT(first_name, ' ', last_name)
WHERE name IS NULL OR name = '';

-- Remove the split columns
ALTER TABLE users DROP COLUMN IF EXISTS last_name;
ALTER TABLE users DROP COLUMN IF EXISTS first_name;
```

## Environment-Specific Considerations

### Development Environment

- Use sample/test data insertions
- Include debug-friendly settings
- Add development-only indexes

### Production Environment

- Always backup before running migrations
- Test migrations on staging first
- Consider maintenance windows for large changes
- Monitor performance impact

### Testing Migration

```sql
-- Test the migration on a copy of production data
-- 1. Create a backup
pg_dump production_db > backup.sql

-- 2. Create test database
createdb test_migration_db

-- 3. Restore backup to test database
psql test_migration_db < backup.sql

-- 4. Run migration on test database
migrate -path database/migration -database "postgres://user:pass@localhost/test_migration_db?sslmode=disable" up

-- 5. Verify results and performance
```

## Troubleshooting

### Common Issues

1. **Migration Stuck**: Check if migration is locked
2. **Partial Migration**: Use transactions for atomic changes
3. **Data Loss**: Always backup before destructive changes
4. **Performance**: Add indexes after bulk data changes

### Recovery Steps

```sql
-- If migration fails and database is in inconsistent state:

-- 1. Check migration status
SELECT * FROM schema_migrations;

-- 2. Manual rollback if needed
-- Run the down migration manually

-- 3. Fix the migration file
-- Correct the issue in the migration

-- 4. Retry migration
-- Run the corrected migration
```

## Best Practices Summary

1. **Version Control**: Always commit migration files to version control
2. **Team Coordination**: Communicate schema changes with team
3. **Testing**: Test migrations on sample data first
4. **Backups**: Always backup production before migrations
5. **Atomic Changes**: Use transactions for related changes
6. **Documentation**: Document complex migrations
7. **Rollback Plan**: Always have a rollback strategy
8. **Monitoring**: Monitor migration performance and impact