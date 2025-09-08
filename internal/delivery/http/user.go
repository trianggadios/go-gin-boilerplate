package http

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trianggadios/go-gin-boilerplate/internal/entity"
	"github.com/trianggadios/go-gin-boilerplate/pkg/paginator"
	"github.com/trianggadios/go-gin-boilerplate/pkg/response"
)

type UserUsecase interface {
	FindByID(ctx context.Context, id int) (entity.User, error)
	CreateUser(ctx context.Context, user *entity.User) error
	FindList(ctx context.Context, req entity.GetListRequest) ([]entity.User, int64, error)
}

type UserHandler struct {
	userUc UserUsecase
}

func NewUserHandler(userUc UserUsecase) *UserHandler {
	return &UserHandler{userUc: userUc}
}

// FindByID godoc
// @Summary Get user by ID
// @Description Get a single user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.ResponseStd{data=entity.UserResponse} "Successfully retrieved user"
// @Failure 400 {object} response.ResponseStd{error=string} "Invalid user ID"
// @Failure 401 {object} response.ResponseStd{error=string} "Unauthorized - Invalid API Key"
// @Failure 404 {object} response.ResponseStd{error=string} "User not found"
// @Failure 500 {object} response.ResponseStd{error=string} "Internal server error"
// @Security ApiKeyAuth
// @Router /api/v1/user/{id} [get]
func (h UserHandler) FindByID(c *gin.Context) {
	var req entity.GetByIDRequest
	if err := c.ShouldBindUri(&req); err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}
	id, _ := strconv.Atoi(req.ID)

	user, err := h.userUc.FindByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}

	response.Success(c,
		response.WithHttpStatusCode(http.StatusOK),
		response.WithData(user.EntityToDetailResponse()))
}

func (h UserHandler) CreateUser(c *gin.Context) {
	var req entity.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}

	user := req.RequestToUserEntity()
	err := h.userUc.CreateUser(c.Request.Context(), user)
	if err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}

	response.Success(c,
		response.WithHttpStatusCode(http.StatusOK),
		response.WithData(user.EntityToDetailResponse()))
}

func (h UserHandler) FindList(c *gin.Context) {
	var req entity.GetListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}

	users, usersCount, err := h.userUc.FindList(c.Request.Context(), req)
	if err != nil {
		response.Error(c, response.WithError(c.Request.Context(), err))
		return
	}

	pagination := paginator.NewPaginator(c.Request, req.Page, usersCount, "page", req.Limit)

	response.Success(c,
		response.WithHttpStatusCode(http.StatusOK),
		response.WithData(entity.ListEntityToListResponse(users)),
		response.WithMetadata(pagination.PaginationResponseMap()),
	)
}
