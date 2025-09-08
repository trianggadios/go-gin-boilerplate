package repository

import (
	"context"

	"github.com/trianggadios/go-gin-boilerplate/internal/entity"
	"github.com/trianggadios/go-gin-boilerplate/pkg/helper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r UserRepository) FindByID(ctx context.Context, id int) (entity.User, error) {
	return gorm.G[entity.User](r.db).Where("id = ?", id).First(ctx)
}

func (r UserRepository) FindByEmail(ctx context.Context, email string) (entity.User, error) {
	return gorm.G[entity.User](r.db).Where("email = ?", email).First(ctx)
}

func (r UserRepository) FindList(ctx context.Context, clause []clause.Expression, repOptions ...helper.Opt) ([]entity.User, error) {
	db := r.db
	for _, fn := range repOptions {
		if nil != fn {
			db = fn(db)
		}
	}
	return gorm.G[entity.User](db, clause...).Find(ctx)
}

func (r UserRepository) Save(ctx context.Context, data *entity.User) error {
	return gorm.G[entity.User](r.db).Create(ctx, data)
}

func (r UserRepository) Update(ctx context.Context, data entity.User) (int, error) {
	return gorm.G[entity.User](r.db).Updates(ctx, data)
}

func (r UserRepository) Delete(ctx context.Context, id int) (int, error) {
	return gorm.G[entity.User](r.db).Where("id = ?", id).Delete(ctx)
}

func (r UserRepository) Count(ctx context.Context, clause []clause.Expression, repOptions ...helper.Opt) (int64, error) {
	db := r.db
	for _, fn := range repOptions {
		if nil != fn {
			db = fn(db)
		}
	}
	return gorm.G[entity.User](db, clause...).Count(ctx, "id")
}
