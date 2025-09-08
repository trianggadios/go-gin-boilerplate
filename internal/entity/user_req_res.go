package entity

type GetByIDRequest struct {
	ID string `uri:"id" binding:"required,number"`
}

type GetListRequest struct {
	Limit int `form:"limit" binding:"required,max=100"`
	Page  int `form:"page" binding:"required,gt=0"`
}

type CreateUserRequest struct {
	Name  string `json:"name" binding:"required,alpha,max=100"`
	Email string `json:"email" binding:"required,email_custom"`
}

func (u CreateUserRequest) RequestToUserEntity() *User {
	return &User{
		Name:      u.Name,
		Email:     u.Email,
		CreatedBy: "SYSTEM",
		UpdatedBy: "SYSTEM",
	}
}

type UserResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
