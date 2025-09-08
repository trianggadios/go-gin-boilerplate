package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/trianggadios/go-gin-boilerplate/internal/entity"
	"github.com/trianggadios/go-gin-boilerplate/internal/usecase/mocks"
	"gorm.io/gorm"
)

func TestNewUserUsecase(t *testing.T) {
	mockRepo := mocks.NewMockUserRepository(t)
	usecase := NewUserUsecase(mockRepo)

	assert.NotNil(t, usecase)
	assert.Equal(t, mockRepo, usecase.userRepo)
}

func TestUserUsecase_FindByID(t *testing.T) {
	type args struct {
		ctx context.Context
		id  int
	}

	tests := []struct {
		name      string
		args      args
		mockSetup func(mockRepo *mocks.MockUserRepository)
		want      entity.User
		wantErr   bool
	}{
		{
			name: "Success - User found",
			args: args{
				ctx: context.Background(),
				id:  1,
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				expectedUser := entity.User{
					ID:        1,
					Name:      "John Doe",
					Email:     "john.doe@example.com",
					CreatedAt: time.Now(),
					CreatedBy: "SYSTEM",
					UpdatedAt: time.Now(),
					UpdatedBy: "SYSTEM",
				}
				mockRepo.EXPECT().FindByID(mock.Anything, 1).Return(expectedUser, nil).Once()
			},
			want: entity.User{
				ID:        1,
				Name:      "John Doe",
				Email:     "john.doe@example.com",
				CreatedAt: time.Now(),
				CreatedBy: "SYSTEM",
				UpdatedAt: time.Now(),
				UpdatedBy: "SYSTEM",
			},
			wantErr: false,
		},
		{
			name: "Error - User not found",
			args: args{
				ctx: context.Background(),
				id:  999,
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByID(mock.Anything, 999).Return(entity.User{}, gorm.ErrRecordNotFound).Once()
			},
			want:    entity.User{},
			wantErr: true,
		},
		{
			name: "Error - Database connection error",
			args: args{
				ctx: context.Background(),
				id:  1,
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByID(mock.Anything, 1).Return(entity.User{}, errors.New("database connection error")).Once()
			},
			want:    entity.User{},
			wantErr: true,
		},
		{
			name: "Success - User found with zero ID",
			args: args{
				ctx: context.Background(),
				id:  0,
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				expectedUser := entity.User{
					ID:        0,
					Name:      "Test User",
					Email:     "test@example.com",
					CreatedAt: time.Now(),
					CreatedBy: "SYSTEM",
				}
				mockRepo.EXPECT().FindByID(mock.Anything, 0).Return(expectedUser, nil).Once()
			},
			want: entity.User{
				ID:        0,
				Name:      "Test User",
				Email:     "test@example.com",
				CreatedAt: time.Now(),
				CreatedBy: "SYSTEM",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			u := NewUserUsecase(mockRepo)
			got, err := u.FindByID(tt.args.ctx, tt.args.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.want, got)
			} else {
				assert.NoError(t, err)
				// Compare non-time fields individually to avoid time precision issues
				assert.Equal(t, tt.want.ID, got.ID)
				assert.Equal(t, tt.want.Name, got.Name)
				assert.Equal(t, tt.want.Email, got.Email)
				assert.Equal(t, tt.want.CreatedBy, got.CreatedBy)
				assert.Equal(t, tt.want.UpdatedBy, got.UpdatedBy)
			}
		})
	}
}

func TestUserUsecase_CreateUser(t *testing.T) {
	type args struct {
		ctx  context.Context
		user entity.User
	}

	tests := []struct {
		name      string
		args      args
		mockSetup func(mockRepo *mocks.MockUserRepository)
		want      error
	}{
		{
			name: "Success - create user",
			args: args{
				ctx: context.Background(),
				user: entity.User{
					Name:      "Don Joe",
					Email:     "don.joe@smmf.co.id",
					CreatedBy: "SYSTEM",
					UpdatedBy: "SYSTEM",
				},
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByEmail(mock.Anything, mock.Anything).Return(entity.User{}, gorm.ErrRecordNotFound).Once()
				mockRepo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Once()
			},
			want: nil,
		},
		{
			name: "Error - FindByEmail - get user data with email",
			args: args{
				ctx: context.Background(),
				user: entity.User{
					Name:      "Don Joe",
					Email:     "don.joe@smmf.co.id",
					CreatedBy: "SYSTEM",
					UpdatedBy: "SYSTEM",
				},
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByEmail(mock.Anything, mock.Anything).Return(entity.User{}, context.DeadlineExceeded).Once()
			},
			want: context.DeadlineExceeded,
		},
		{
			name: "Error - user email is exist",
			args: args{
				ctx: context.Background(),
				user: entity.User{
					Name:      "Don Joe",
					Email:     "don.joe@smmf.co.id",
					CreatedBy: "SYSTEM",
					UpdatedBy: "SYSTEM",
				},
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByEmail(mock.Anything, mock.Anything).Return(entity.User{ID: 1, Name: "Don Joe", Email: "don.joe@smmf.co.id"}, nil).Once()
			},
			want: errors.New("unknown error code: 4"),
		},
		{
			name: "Error - Save - saving data user",
			args: args{
				ctx: context.Background(),
				user: entity.User{
					Name:      "Don Joe",
					Email:     "don.joe@smmf.co.id",
					CreatedBy: "SYSTEM",
					UpdatedBy: "SYSTEM",
				},
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.EXPECT().FindByEmail(mock.Anything, mock.Anything).Return(entity.User{}, gorm.ErrRecordNotFound).Once()
				mockRepo.EXPECT().Save(mock.Anything, mock.Anything).Return(context.DeadlineExceeded).Once()
			},
			want: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := mocks.NewMockUserRepository(t)
			tt.mockSetup(mockRepo)

			u := NewUserUsecase(mockRepo)
			err := u.CreateUser(tt.args.ctx, &tt.args.user)

			assert.Equal(t, tt.want, err)
		})
	}
}

func TestUserUsecase_FindByID_ContextCancellation(t *testing.T) {
	mockRepo := mocks.NewMockUserRepository(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel the context immediately

	mockRepo.EXPECT().FindByID(ctx, 1).Return(entity.User{}, context.Canceled).Once()

	u := NewUserUsecase(mockRepo)
	got, err := u.FindByID(ctx, 1)

	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
	assert.Equal(t, entity.User{}, got)
}
