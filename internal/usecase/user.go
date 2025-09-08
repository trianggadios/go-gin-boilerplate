package usecase

import (
	"context"
	"errors"

	"github.com/trianggadios/go-gin-boilerplate/internal/entity"
	"github.com/trianggadios/go-gin-boilerplate/pkg/helper"
	"github.com/trianggadios/go-gin-boilerplate/pkg/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository interface {
	FindByID(ctx context.Context, id int) (entity.User, error)
	FindByEmail(ctx context.Context, email string) (entity.User, error)
	FindList(ctx context.Context, clause []clause.Expression, repOptions ...helper.Opt) ([]entity.User, error)
	Save(ctx context.Context, data *entity.User) error
	Count(ctx context.Context, clause []clause.Expression, repOptions ...helper.Opt) (int64, error)
	// Update(ctx context.Context, data entity.User) (int, error)
	// Delete(ctx context.Context, id int) (int, error)

}

type UserUsecase struct {
	userRepo UserRepository
}

func NewUserUsecase(userRepo UserRepository) *UserUsecase {
	return &UserUsecase{userRepo: userRepo}
}

func (u UserUsecase) FindByID(ctx context.Context, id int) (entity.User, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		helper.ConstructLogError(ctx, err).Err("func u.userRepo.FindByID got error")
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return user, response.NewStdErrCode("3", err)
		}
		return user, err
	}
	return user, nil
}

func (u UserUsecase) CreateUser(ctx context.Context, user *entity.User) error {
	existUser, err := u.userRepo.FindByEmail(ctx, user.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		helper.ConstructLogError(ctx, err).Err("func u.userRepo.FindByEmail got error")
		return err
	}

	if existUser.IsDataExist() {
		return response.NewStdErrCode("4", err)
	}

	if err := u.userRepo.Save(ctx, user); err != nil {
		helper.ConstructLogError(ctx, err).Err("func u.userRepo.Save got error")
		return err
	}
	return nil
}

func (u UserUsecase) FindList(ctx context.Context, req entity.GetListRequest) ([]entity.User, int64, error) {
	clauseBuilder := helper.NewClauseBuilder()

	usersCount, err := u.userRepo.Count(ctx, clauseBuilder.Build())
	if err != nil {
		helper.ConstructLogError(ctx, err).Err("func u.userRepo.Count got error")
		return nil, 0, err
	}

	users, err := u.userRepo.FindList(ctx, clauseBuilder.Clone().WithPagination(req.Limit, req.Page).Build())
	if err != nil {
		helper.ConstructLogError(ctx, err).Err("func u.userRepo.FindList got error")
		return nil, 0, err
	}
	return users, usersCount, nil
}
