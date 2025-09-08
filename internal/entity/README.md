# Entity Package

The `entity` package contains the domain entities (data models) for the application. It defines the core business objects, their database representations using GORM, and provides transformation methods between different data representations (entities, requests, responses).

## Features

- **GORM Integration**: Database entities with GORM annotations
- **Data Transformation**: Methods to convert between entity and DTO formats
- **Validation Support**: Request structures with validation tags
- **Soft Delete Support**: Built-in soft delete functionality
- **Audit Fields**: Standard audit fields (created_at, created_by, updated_at, updated_by)
- **Custom Table Names**: Configurable database table names

## Package Structure

```
internal/entity/
|__ README.md           # This documentation
|__ user.go            # User entity and transformation methods
|__ user_req_res.go    # User request/response DTOs
```

## Core Components

### Entity Structure

All entities follow a standard structure with audit fields:

```go
type EntityBase struct {
    ID        int64          `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    CreatedAt time.Time      `gorm:"column:created_at;type:timestamp"`
    CreatedBy string         `gorm:"column:created_by;type:varchar(50)"`
    UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamp"`
    UpdatedBy string         `gorm:"column:updated_by;type:varchar(50)"`
    DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}
```

### User Entity

```go
type User struct {
    ID        int64          `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    Name      string         `gorm:"column:reference_no;type:varchar(100);not null"`
    Email     string         `gorm:"column:email;type:varchar(50);not null"`
    CreatedAt time.Time      `gorm:"column:created_at;type:timestamp"`
    CreatedBy string         `gorm:"column:created_by;type:varchar(50)"`
    UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamp"`
    UpdatedBy string         `gorm:"column:updated_by;type:varchar(50)"`
    DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}
```

### Request/Response DTOs

```go
// UserRequest represents the structure for user creation/update requests
type UserRequest struct {
    Name  string `json:"name" validate:"required,alpha"`
    Email string `json:"email" validate:"required,email"`
}

// UserResponse represents the structure for user API responses
type UserResponse struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

## Usage

### Entity Definition

When creating new entities, follow this pattern:

```go
package entity

import (
    "time"
    "gorm.io/gorm"
)

type Product struct {
    ID          int64          `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    Name        string         `gorm:"column:name;type:varchar(100);not null"`
    Price       float64        `gorm:"column:price;type:decimal(10,2);not null"`
    Description string         `gorm:"column:description;type:text"`
    CreatedAt   time.Time      `gorm:"column:created_at;type:timestamp"`
    CreatedBy   string         `gorm:"column:created_by;type:varchar(50)"`
    UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamp"`
    UpdatedBy   string         `gorm:"column:updated_by;type:varchar(50)"`
    DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName specifies the database table name for this entity
func (Product) TableName() string {
    return "product"
}
```

### Entity Transformation Methods

```go
// Single entity to response
func (u *User) EntityToDetailResponse() *UserResponse {
    return &UserResponse{
        ID:    int(u.ID),
        Name:  u.Name,
        Email: u.Email,
    }
}

// Multiple entities to response list
func UsersToResponse(users []User) []UserResponse {
    listUser := make([]UserResponse, len(users))
    for i := 0; i < len(users); i++ {
        listUser[i] = UserResponse{
            ID:    int(users[i].ID),
            Name:  users[i].Name,
            Email: users[i].Email,
        }
    }
    return listUser
}
```

### Request/Response DTOs

```go
// Request DTO with validation
type CreateProductRequest struct {
    Name        string  `json:"name" validate:"required,min=2,max=100"`
    Price       float64 `json:"price" validate:"required,gt=0"`
    Description string  `json:"description" validate:"max=500"`
}

// Response DTO
type ProductResponse struct {
    ID          int     `json:"id"`
    Name        string  `json:"name"`
    Price       float64 `json:"price"`
    Description string  `json:"description"`
    CreatedAt   string  `json:"created_at"`
}
```

## GORM Annotations Guide

### Common Field Types

```go
type Example struct {
    // Primary Key
    ID int64 `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    
    // String fields
    Name  string `gorm:"column:name;type:varchar(100);not null"`
    Email string `gorm:"column:email;type:varchar(50);not null;unique"`
    
    // Numeric fields
    Age   int     `gorm:"column:age;type:integer"`
    Price float64 `gorm:"column:price;type:decimal(10,2)"`
    
    // Boolean fields
    IsActive bool `gorm:"column:is_active;type:boolean;default:true"`
    
    // Text fields
    Description string `gorm:"column:description;type:text"`
    
    // Date/Time fields
    CreatedAt time.Time `gorm:"column:created_at;type:timestamp"`
    
    // Soft delete
    DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}
```

### Index Definitions

```go
type User struct {
    Email string `gorm:"column:email;type:varchar(50);not null;unique;index"`
    Name  string `gorm:"column:name;type:varchar(100);index"`
}

// Or using struct tags for composite indexes
type User struct {
    Email  string `gorm:"column:email;type:varchar(50);not null"`
    Status string `gorm:"column:status;type:varchar(20)"`
} `gorm:"index:idx_email_status,unique"`
```

## Validation Tags

### Common Validation Rules

```go
type UserRequest struct {
    // Required field
    Name string `json:"name" validate:"required"`
    
    // Email validation
    Email string `json:"email" validate:"required,email"`
    
    // String length validation
    Username string `json:"username" validate:"required,min=3,max=20"`
    
    // Numeric validation
    Age int `json:"age" validate:"required,min=18,max=120"`
    
    // Pattern validation
    Phone string `json:"phone" validate:"required,e164"`
    
    // Custom validation
    Password string `json:"password" validate:"required,min=8,containsany=!@#$%^&*"`
    
    // Alpha characters only
    FirstName string `json:"first_name" validate:"required,alpha"`
    
    // Alphanumeric characters only
    Code string `json:"code" validate:"required,alphanum"`
}
```

## Entity Relationships

### One-to-Many Example

```go
type User struct {
    ID       int64     `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    Name     string    `gorm:"column:name;type:varchar(100);not null"`
    Email    string    `gorm:"column:email;type:varchar(50);not null;unique"`
    Orders   []Order   `gorm:"foreignKey:UserID"`
}

type Order struct {
    ID     int64  `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    UserID int64  `gorm:"column:user_id;type:bigint;not null"`
    Total  float64 `gorm:"column:total;type:decimal(10,2);not null"`
    User   User    `gorm:"foreignKey:UserID"`
}
```

### Many-to-Many Example

```go
type User struct {
    ID    int64  `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    Name  string `gorm:"column:name;type:varchar(100);not null"`
    Roles []Role `gorm:"many2many:user_roles;"`
}

type Role struct {
    ID    int64  `gorm:"column:id;primaryKey;autoIncrement;type:bigserial"`
    Name  string `gorm:"column:name;type:varchar(50);not null"`
    Users []User `gorm:"many2many:user_roles;"`
}
```

## Database Operations Example

```go
// In your service layer
func (s *userService) CreateUser(req entity.UserRequest) (*entity.UserResponse, error) {
    user := entity.User{
        Name:      req.Name,
        Email:     req.Email,
        CreatedBy: "system",
        UpdatedBy: "system",
    }
    
    if err := s.db.Create(&user).Error; err != nil {
        return nil, err
    }
    
    return user.EntityToDetailResponse(), nil
}

func (s *userService) GetUsers() ([]entity.UserResponse, error) {
    var users []entity.User
    if err := s.db.Find(&users).Error; err != nil {
        return nil, err
    }
    
    return entity.UsersToResponse(users), nil
}
```

## Best Practices

1. **Consistent Naming**: Use consistent naming conventions for database columns and struct fields
2. **Validation**: Always include appropriate validation tags on request DTOs
3. **Transformation Methods**: Provide methods to convert between entity and DTO formats
4. **Audit Fields**: Include standard audit fields (created_at, created_by, etc.) in all entities
5. **Table Names**: Explicitly define table names using the `TableName()` method
6. **Soft Delete**: Use GORM's soft delete feature for data retention
7. **Indexes**: Add appropriate database indexes for frequently queried fields
8. **Separation of Concerns**: Keep request/response DTOs separate from entity definitions
9. **Field Mapping**: Use GORM column tags to explicitly map struct fields to database columns
10. **Documentation**: Document complex relationships and business rules in comments

## File Organization

- `{entity_name}.go`: Contains the main entity struct and transformation methods
- `{entity_name}_req_res.go`: Contains request and response DTOs for the entity
- Keep related entities in the same package but separate files for clarity

## Dependencies

- `gorm.io/gorm`: Object-Relational Mapping
- `github.com/go-playground/validator/v10`: Struct validation (for request DTOs)
- `time`: Standard library for timestamp fields