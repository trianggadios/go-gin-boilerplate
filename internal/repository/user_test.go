package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trianggadios/go-gin-boilerplate/internal/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, mock
}

func TestNewUserRepository(t *testing.T) {
	db, _ := setupTestDB(t)
	repo := NewUserRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestUserRepository_FindByID(t *testing.T) {
	tests := []struct {
		name        string
		userID      int
		setupMock   func(mock sqlmock.Sqlmock)
		expectedErr bool
		errType     error
	}{
		{
			name:   "success - user found",
			userID: 1,
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at", "created_by", "updated_at", "updated_by", "deleted_at"}).
					AddRow(1, "John Doe", "john@example.com", time.Now(), "system", time.Now(), "system", nil)

				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE id = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs(1, 1).
					WillReturnRows(rows)
			},
			expectedErr: false,
		},
		{
			name:   "error - user not found",
			userID: 999,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE id = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs(999, 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectedErr: true,
			errType:     gorm.ErrRecordNotFound,
		},
		{
			name:   "error - database error",
			userID: 1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE id = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs(1, 1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedErr: true,
			errType:     sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			user, err := repo.FindByID(ctx, tt.userID)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
				assert.Empty(t, user.ID)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, int64(tt.userID), user.ID)
				assert.Equal(t, "John Doe", user.Name)
				assert.Equal(t, "john@example.com", user.Email)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_FindByEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		setupMock   func(mock sqlmock.Sqlmock)
		expectedErr bool
		errType     error
	}{
		{
			name:  "success - user found",
			email: "john@example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at", "created_by", "updated_at", "updated_by", "deleted_at"}).
					AddRow(1, "John Doe", "john@example.com", time.Now(), "system", time.Now(), "system", nil)

				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE email = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs("john@example.com", 1).
					WillReturnRows(rows)
			},
			expectedErr: false,
		},
		{
			name:  "error - user not found",
			email: "notfound@example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE email = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs("notfound@example.com", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			expectedErr: true,
			errType:     gorm.ErrRecordNotFound,
		},
		{
			name:  "error - database error",
			email: "john@example.com",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE email = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
					WithArgs("john@example.com", 1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedErr: true,
			errType:     sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			user, err := repo.FindByEmail(ctx, tt.email)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
				assert.Empty(t, user.ID)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, int64(1), user.ID)
				assert.Equal(t, "John Doe", user.Name)
				assert.Equal(t, tt.email, user.Email)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_FindList(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expectedLen int
		expectedErr bool
		errType     error
	}{
		{
			name: "success - multiple users found",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at", "created_by", "updated_at", "updated_by", "deleted_at"}).
					AddRow(1, "John Doe", "john@example.com", time.Now(), "system", time.Now(), "system", nil).
					AddRow(2, "Jane Smith", "jane@example.com", time.Now(), "system", time.Now(), "system", nil)

				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE "user"."deleted_at" IS NULL`)).
					WillReturnRows(rows)
			},
			expectedLen: 2,
			expectedErr: false,
		},
		{
			name: "success - no users found",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at", "created_by", "updated_at", "updated_by", "deleted_at"})

				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE "user"."deleted_at" IS NULL`)).
					WillReturnRows(rows)
			},
			expectedLen: 0,
			expectedErr: false,
		},
		{
			name: "error - database error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE "user"."deleted_at" IS NULL`)).
					WillReturnError(sql.ErrConnDone)
			},
			expectedLen: 0,
			expectedErr: true,
			errType:     sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			users, err := repo.FindList(ctx, []clause.Expression{})

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
				assert.Nil(t, users)
			} else {
				assert.NoError(t, err)
				assert.Len(t, users, tt.expectedLen)
				if tt.expectedLen > 0 {
					assert.Equal(t, "John Doe", users[0].Name)
					assert.Equal(t, "john@example.com", users[0].Email)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_Save(t *testing.T) {
	tests := []struct {
		name        string
		user        *entity.User
		setupMock   func(mock sqlmock.Sqlmock)
		expectedErr bool
		errType     error
	}{
		{
			name: "success - user created",
			user: &entity.User{
				Name:      "John Doe",
				Email:     "john@example.com",
				CreatedBy: "system",
				UpdatedBy: "system",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "user" ("name","email","created_at","created_by","updated_at","updated_by","deleted_at") VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING "id"`)).
					WithArgs("John Doe", "john@example.com", sqlmock.AnyArg(), "system", sqlmock.AnyArg(), "system", nil).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				mock.ExpectCommit()
			},
			expectedErr: false,
		},
		{
			name: "error - database error",
			user: &entity.User{
				Name:      "John Doe",
				Email:     "john@example.com",
				CreatedBy: "system",
				UpdatedBy: "system",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "user" ("name","email","created_at","created_by","updated_at","updated_by","deleted_at") VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING "id"`)).
					WithArgs("John Doe", "john@example.com", sqlmock.AnyArg(), "system", sqlmock.AnyArg(), "system", nil).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			expectedErr: true,
			errType:     sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			err := repo.Save(ctx, tt.user)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
			} else {
				assert.NoError(t, err)
				assert.NotZero(t, tt.user.ID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_Update(t *testing.T) {
	tests := []struct {
		name         string
		user         entity.User
		setupMock    func(mock sqlmock.Sqlmock)
		expectedRows int
		expectedErr  bool
		errType      error
	}{
		{
			name: "success - user updated",
			user: entity.User{
				ID:        1,
				Name:      "John Updated",
				Email:     "john.updated@example.com",
				UpdatedBy: "admin",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "id"=$1,"name"=$2,"email"=$3,"updated_at"=$4,"updated_by"=$5 WHERE "user"."deleted_at" IS NULL AND "id" = $6`)).
					WithArgs(1, "John Updated", "john.updated@example.com", sqlmock.AnyArg(), "admin", 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectedRows: 1,
			expectedErr:  false,
		},
		{
			name: "success - no rows affected",
			user: entity.User{
				ID:        999,
				Name:      "Non Existent",
				Email:     "nonexistent@example.com",
				UpdatedBy: "admin",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "id"=$1,"name"=$2,"email"=$3,"updated_at"=$4,"updated_by"=$5 WHERE "user"."deleted_at" IS NULL AND "id" = $6`)).
					WithArgs(999, "Non Existent", "nonexistent@example.com", sqlmock.AnyArg(), "admin", 999).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectCommit()
			},
			expectedRows: 0,
			expectedErr:  false,
		},
		{
			name: "error - database error",
			user: entity.User{
				ID:        1,
				Name:      "John Updated",
				Email:     "john.updated@example.com",
				UpdatedBy: "admin",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "id"=$1,"name"=$2,"email"=$3,"updated_at"=$4,"updated_by"=$5 WHERE "user"."deleted_at" IS NULL AND "id" = $6`)).
					WithArgs(1, "John Updated", "john.updated@example.com", sqlmock.AnyArg(), "admin", 1).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			expectedRows: 0,
			expectedErr:  true,
			errType:      sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			rowsAffected, err := repo.Update(ctx, tt.user)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRows, rowsAffected)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_Delete(t *testing.T) {
	tests := []struct {
		name         string
		userID       int
		setupMock    func(mock sqlmock.Sqlmock)
		expectedRows int
		expectedErr  bool
		errType      error
	}{
		{
			name:   "success - user deleted",
			userID: 1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "deleted_at"=$1 WHERE id = $2 AND "user"."deleted_at" IS NULL`)).
					WithArgs(sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectedRows: 1,
			expectedErr:  false,
		},
		{
			name:   "success - no rows affected",
			userID: 999,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "deleted_at"=$1 WHERE id = $2 AND "user"."deleted_at" IS NULL`)).
					WithArgs(sqlmock.AnyArg(), 999).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectCommit()
			},
			expectedRows: 0,
			expectedErr:  false,
		},
		{
			name:   "error - database error",
			userID: 1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(`UPDATE "user" SET "deleted_at"=$1 WHERE id = $2 AND "user"."deleted_at" IS NULL`)).
					WithArgs(sqlmock.AnyArg(), 1).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			expectedRows: 0,
			expectedErr:  true,
			errType:      sql.ErrConnDone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewUserRepository(db)
			tt.setupMock(mock)

			ctx := context.Background()
			rowsAffected, err := repo.Delete(ctx, tt.userID)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRows, rowsAffected)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserRepository_WithContext(t *testing.T) {
	t.Run("context cancellation", func(t *testing.T) {
		db, _ := setupTestDB(t)
		repo := NewUserRepository(db)

		// Create a context that is already cancelled
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		// When context is already canceled, GORM will return context.Canceled immediately
		// without executing the SQL query
		_, err := repo.FindByID(ctx, 1)
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("context timeout", func(t *testing.T) {
		db, _ := setupTestDB(t)
		repo := NewUserRepository(db)

		// Create a context with very short timeout
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		// Let the context timeout
		time.Sleep(1 * time.Millisecond)

		// When context is already timed out, GORM will return context.DeadlineExceeded immediately
		// without executing the SQL query
		_, err := repo.FindByID(ctx, 1)
		assert.Error(t, err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})
}

// Benchmark tests
func BenchmarkUserRepository_FindByID(b *testing.B) {
	db, mock := setupBenchmarkDB(b)
	repo := NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at", "created_by", "updated_at", "updated_by", "deleted_at"}).
		AddRow(1, "John Doe", "john@example.com", time.Now(), "system", time.Now(), "system", nil)

	for i := 0; i < b.N; i++ {
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user" WHERE id = $1 AND "user"."deleted_at" IS NULL ORDER BY "user"."id" LIMIT $2`)).
			WithArgs(1, 1).
			WillReturnRows(rows)
	}

	ctx := context.Background()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = repo.FindByID(ctx, 1)
	}
}

func setupBenchmarkDB(b *testing.B) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("Failed to create mock: %v", err)
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		b.Fatalf("Failed to create GORM DB: %v", err)
	}

	return gormDB, mock
}
