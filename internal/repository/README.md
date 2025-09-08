# Repository Package

The `repository` package implements the data access layer of the application, providing an abstraction between the business logic and the database. It follows the Repository pattern to encapsulate data access logic and provide a clean interface for CRUD operations.

## Features

- **Repository Pattern**: Clean separation between business logic and data access
- **GORM Integration**: Utilizes GORM's generic methods for type-safe database operations
- **Context Support**: All operations support Go context for timeout and cancellation
- **Generic Operations**: Leverages GORM's generic `gorm.G[T]` for type-safe queries
- **Error Handling**: Proper error propagation from database operations
- **Dependency Injection**: Constructor pattern for easy testing and dependency management

## Core Components

### User Repository

The `userRepository` struct implements common CRUD operations for the User entity:

```go
type userRepository struct {
    db *gorm.DB
}
```

#### Constructor

```go
func NewUserRepository(db *gorm.DB) *userRepository
```

Creates a new instance of the user repository with the provided GORM database connection.

#### Methods

##### FindByID
```go
func (r userRepository) FindByID(ctx context.Context, id int) (entity.User, error)
```
Retrieves a user by their unique ID.

**Parameters:**
- `ctx`: Context for timeout and cancellation
- `id`: The user's unique identifier

**Returns:**
- `entity.User`: The user entity if found
- `error`: Error if user not found or database error

##### FindByEmail
```go
func (r userRepository) FindByEmail(ctx context.Context, email string) (entity.User, error)
```
Retrieves a user by their email address.

**Parameters:**
- `ctx`: Context for timeout and cancellation
- `email`: The user's email address

**Returns:**
- `entity.User`: The user entity if found
- `error`: Error if user not found or database error

##### FindList
```go
func (r userRepository) FindList(ctx context.Context) ([]entity.User, error)
```
Retrieves all users from the database.

**Parameters:**
- `ctx`: Context for timeout and cancellation

**Returns:**
- `[]entity.User`: Slice of all user entities
- `error`: Error if database operation fails

##### Save
```go
func (r userRepository) Save(ctx context.Context, data *entity.User) error
```
Creates a new user record in the database.

**Parameters:**
- `ctx`: Context for timeout and cancellation
- `data`: Pointer to the user entity to be created

**Returns:**
- `error`: Error if creation fails

##### Update
```go
func (r userRepository) Update(ctx context.Context, data entity.User) (int, error)
```
Updates an existing user record in the database.

**Parameters:**
- `ctx`: Context for timeout and cancellation
- `data`: User entity with updated data

**Returns:**
- `int`: Number of affected rows
- `error`: Error if update fails

##### Delete
```go
func (r userRepository) Delete(ctx context.Context, id int) (int, error)
```
Soft deletes a user record by ID (using GORM's soft delete feature).

**Parameters:**
- `ctx`: Context for timeout and cancellation
- `id`: The user's unique identifier

**Returns:**
- `int`: Number of affected rows
- `error`: Error if deletion fails

## Usage Examples

### Basic Setup

```go
import (
    "context"
    "github.com/trianggadios/go-gin-boilerplate/internal/repository"
    "github.com/trianggadios/go-gin-boilerplate/internal/entity"
)

// Initialize repository with database connection
userRepo := repository.NewUserRepository(db)
```

### Create a New User

```go
func CreateUser(userRepo *repository.userRepository) error {
    ctx := context.Background()
    
    newUser := &entity.User{
        Name:      "John Doe",
        Email:     "john.doe@example.com",
        CreatedBy: "system",
        UpdatedBy: "system",
    }
    
    if err := userRepo.Save(ctx, newUser); err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    
    return nil
}
```

### Find User by ID

```go
func GetUserByID(userRepo *repository.userRepository, userID int) (*entity.User, error) {
    ctx := context.Background()
    
    user, err := userRepo.FindByID(ctx, userID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fmt.Errorf("user not found")
        }
        return nil, fmt.Errorf("failed to fetch user: %w", err)
    }
    
    return &user, nil
}
```

### Find User by Email

```go
func GetUserByEmail(userRepo *repository.userRepository, email string) (*entity.User, error) {
    ctx := context.Background()
    
    user, err := userRepo.FindByEmail(ctx, email)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fmt.Errorf("user with email %s not found", email)
        }
        return nil, fmt.Errorf("failed to fetch user: %w", err)
    }
    
    return &user, nil
}
```

### Update User

```go
func UpdateUser(userRepo *repository.userRepository, userID int, name string) error {
    ctx := context.Background()
    
    // First, fetch the existing user
    user, err := userRepo.FindByID(ctx, userID)
    if err != nil {
        return fmt.Errorf("user not found: %w", err)
    }
    
    // Update fields
    user.Name = name
    user.UpdatedBy = "admin"
    user.UpdatedAt = time.Now()
    
    // Save changes
    rowsAffected, err := userRepo.Update(ctx, user)
    if err != nil {
        return fmt.Errorf("failed to update user: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("no rows were updated")
    }
    
    return nil
}
```

### Delete User

```go
func DeleteUser(userRepo *repository.userRepository, userID int) error {
    ctx := context.Background()
    
    rowsAffected, err := userRepo.Delete(ctx, userID)
    if err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("no user found with ID %d", userID)
    }
    
    return nil
}
```

### List All Users

```go
func GetAllUsers(userRepo *repository.userRepository) ([]entity.User, error) {
    ctx := context.Background()
    
    users, err := userRepo.FindList(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch users: %w", err)
    }
    
    return users, nil
}
```

## Advanced Usage

### With Context Timeout

```go
func GetUserWithTimeout(userRepo *repository.userRepository, userID int) (*entity.User, error) {
    // Create context with 5-second timeout
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    user, err := userRepo.FindByID(ctx, userID)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            return nil, fmt.Errorf("request timed out")
        }
        return nil, fmt.Errorf("failed to fetch user: %w", err)
    }
    
    return &user, nil
}
```

### Error Handling Patterns

```go
func HandleUserOperations(userRepo *repository.userRepository) {
    ctx := context.Background()
    
    // Handle not found errors
    user, err := userRepo.FindByID(ctx, 999)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            log.Println("User not found")
            return
        }
        log.Printf("Database error: %v", err)
        return
    }
    
    // Handle creation errors
    newUser := &entity.User{Email: "invalid-email"}
    if err := userRepo.Save(ctx, newUser); err != nil {
        log.Printf("Failed to create user: %v", err)
        return
    }
}
```

## Repository Interface Pattern

For better testability and dependency inversion, consider defining interfaces:

```go
// UserRepositoryInterface defines the contract for user data operations
type UserRepositoryInterface interface {
    FindByID(ctx context.Context, id int) (entity.User, error)
    FindByEmail(ctx context.Context, email string) (entity.User, error)
    FindList(ctx context.Context) ([]entity.User, error)
    Save(ctx context.Context, data *entity.User) error
    Update(ctx context.Context, data entity.User) (int, error)
    Delete(ctx context.Context, id int) (int, error)
}

// Ensure userRepository implements the interface
var _ UserRepositoryInterface = (*userRepository)(nil)
```

## Testing

### Mock Repository for Testing

```go
type mockUserRepository struct {
    users map[int]entity.User
}

func NewMockUserRepository() *mockUserRepository {
    return &mockUserRepository{
        users: make(map[int]entity.User),
    }
}

func (m *mockUserRepository) FindByID(ctx context.Context, id int) (entity.User, error) {
    user, exists := m.users[id]
    if !exists {
        return entity.User{}, gorm.ErrRecordNotFound
    }
    return user, nil
}

// Implement other methods...
```

## Best Practices

1. **Always Use Context**: Pass context to all repository methods for timeout and cancellation support
2. **Error Handling**: Check for specific errors like `gorm.ErrRecordNotFound`
3. **Transaction Support**: Use GORM transactions for operations that require atomicity
4. **Validation**: Validate input parameters before database operations
5. **Logging**: Add appropriate logging for debugging and monitoring
6. **Interface Segregation**: Define interfaces for better testability
7. **Connection Management**: Let GORM handle connection pooling through the injected `*gorm.DB`

## Performance Considerations

- **Indexing**: Ensure database indexes exist for frequently queried fields (ID, Email)
- **Pagination**: Implement pagination for `FindList` operations with large datasets
- **Query Optimization**: Use GORM's query optimization features like `Select()`, `Preload()`
- **Connection Pooling**: Configure appropriate connection pool settings in the database package

## Dependencies

- `gorm.io/gorm`: Object-Relational Mapping library
- `context`: Go standard library for context handling
- `github.com/trianggadios/go-gin-boilerplate/internal/entity`: Entity definitions