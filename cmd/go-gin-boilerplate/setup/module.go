package setup

import (
	"github.com/trianggadios/go-gin-boilerplate/internal/delivery/http"
	"github.com/trianggadios/go-gin-boilerplate/internal/repository"
	"github.com/trianggadios/go-gin-boilerplate/internal/usecase"
	"gorm.io/gorm"
)

type Repository struct {
	UserRepo *repository.UserRepository
}

type Usecase struct {
	UserUc *usecase.UserUsecase
}

type Handler struct {
	UserH *http.UserHandler
}

func InitRepository(db *gorm.DB) *Repository {
	return &Repository{
		UserRepo: repository.NewUserRepository(db),
	}
}

func InitUsecase(repo *Repository) *Usecase {
	return &Usecase{
		UserUc: usecase.NewUserUsecase(repo.UserRepo),
	}
}

func InitHandler(uc *Usecase) *Handler {
	return &Handler{
		UserH: http.NewUserHandler(uc.UserUc),
	}
}
