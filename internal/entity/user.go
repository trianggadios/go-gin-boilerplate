package entity

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        int64          `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
	Name      string         `gorm:"column:name;type:varchar(100);not null"`
	Email     string         `gorm:"column:email;type:varchar(50);not null"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamp"`
	CreatedBy string         `gorm:"column:created_by;type:varchar(50)"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamp"`
	UpdatedBy string         `gorm:"column:updated_by;type:varchar(50)"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (User) TableName() string {
	return "user"
}

func (u User) EntityToDetailResponse() *UserResponse {
	return &UserResponse{
		ID:    int(u.ID),
		Name:  u.Name,
		Email: u.Email,
	}
}

func ListEntityToListResponse(users []User) []UserResponse {
	var listResp []UserResponse
	for _, user := range users {
		listResp = append(listResp, *user.EntityToDetailResponse())
	}
	return listResp
}

func (u User) IsDataExist() bool {
	return u.ID != 0
}
