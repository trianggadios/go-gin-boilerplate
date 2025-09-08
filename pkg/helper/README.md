# Helper Package

The `pkg/helper` package provides a collection of utility functions and helpers that enhance the functionality of the Go Gin Boilerplate application. These helpers focus on logging, database query building, and GORM operations optimization.

## Overview

This package contains reusable utility functions that simplify common tasks throughout the application, including:

- **Error Logging**: Structured error logging with stack traces and detailed error information
- **Database Query Building**: Dynamic GORM query construction with fluent API
- **GORM Options**: Functional options pattern for flexible database operations

## Package Structure

```
pkg/helper/
├── logwriter.go        # Error logging utilities with stack traces
├── clause_builder.go   # GORM clause builder for dynamic queries
├── gorm_option.go      # GORM functional options for flexible queries
└── README.md           # This documentation
```

## Modules

### 1. Log Writer (`logwriter.go`)

**Purpose**: Provides structured error logging with stack trace capture and detailed error information.

#### Key Features

- **Stack Trace Capture**: Automatically captures and formats stack traces
- **Error Details**: Support for additional error context and parameters
- **Context Integration**: Seamless integration with context-based logging
- **Configurable Depth**: Customizable stack trace depth and caller skip

#### Types and Constants

```go
const (
    LogTypeError         = "log_error"
    LogTypeInformational = "log_informational"
)

type ErrorLogConfig struct {
    CallerSkip int        // Number of stack frames to skip
    Depth      log.Depth  // Stack trace depth
}

type ErrorLog struct {
    Error      string        `json:"message"`
    StackTrace []stackTrace  `json:"stack_trace"`
    Detail     []ErrorDetail `json:"details"`
}

type ErrorDetail struct {
    Param       string `json:"param"`
    Description string `json:"description"`
}
```

#### Functions

##### `BuildErrorLog(err error, opts ...ErrorLogOptions) *ErrorLog`

Creates a structured error log with stack trace information.

**Parameters**:
- `err`: The error to log
- `opts`: Optional configuration options

**Returns**: Structured error log with stack trace

**Example**:
```go
err := errors.New("database connection failed")
errorLog := helper.BuildErrorLog(err)

// With options
errorLog := helper.BuildErrorLog(err, 
    helper.WithCallerSkip(3),
    helper.WithDepth(log.Full),
)
```

##### `BuildErrorLogWithDetails(err error, detailErrors []ErrorDetail, opts ...ErrorLogOptions) *ErrorLog`

Creates a structured error log with additional error details and context.

**Parameters**:
- `err`: The error to log
- `detailErrors`: Additional error context and parameters
- `opts`: Optional configuration options

**Returns**: Structured error log with details and stack trace

**Example**:
```go
details := []helper.ErrorDetail{
    {Param: "user_id", Description: "Invalid user ID format"},
    {Param: "email", Description: "Email already exists"},
}

errorLog := helper.BuildErrorLogWithDetails(err, details)
```

##### `ConstructLogError(ctx context.Context, err error, opt ...ErrorLogOptions) log.Logger`

Creates a context-aware error logger with structured error information.

**Parameters**:
- `ctx`: Request context
- `err`: The error to log
- `opt`: Optional configuration options

**Returns**: Configured logger instance

**Example**:
```go
func (r *userRepository) CreateUser(ctx context.Context, user *entity.User) error {
    if err := r.db.Create(user).Error; err != nil {
        logger := helper.ConstructLogError(ctx, err)
        logger.Error("Failed to create user")
        return err
    }
    return nil
}
```

##### `ConstructLogInformation(ctx context.Context) log.Logger`

Creates a context-aware informational logger.

**Example**:
```go
func (u *userUsecase) ProcessUser(ctx context.Context, userID string) {
    logger := helper.ConstructLogInformation(ctx)
    logger.Info("Processing user", log.String("user_id", userID))
}
```

#### Configuration Options

##### `WithCallerSkip(skip int) ErrorLogOptions`

Configures the number of stack frames to skip when capturing stack trace.

##### `WithDepth(depth log.Depth) ErrorLogOptions`

Configures the depth of stack trace capture.

### 2. Clause Builder (`clause_builder.go`)

**Purpose**: Provides a fluent API for building dynamic GORM queries with common patterns like pagination, search, filtering, and sorting.

#### Key Features

- **Fluent Interface**: Chainable method calls for readable query building
- **Pagination Support**: Built-in pagination with limit and offset
- **Search Functionality**: Multi-column search with LIKE operations
- **Date Range Filtering**: Time-based filtering support
- **Sorting**: Configurable sorting with multiple options
- **Immutable Operations**: Clone support for query reuse

#### Types

```go
type ClauseBuilder struct {
    clauses []clause.Expression
}
```

#### Functions

##### `NewClauseBuilder() *ClauseBuilder`

Creates a new clause builder instance.

**Example**:
```go
builder := helper.NewClauseBuilder()
```

##### `Clone() *ClauseBuilder`

Creates a copy of the current builder for reuse without affecting the original.

**Example**:
```go
baseBuilder := helper.NewClauseBuilder().WithSort("created_at", "desc")
userBuilder := baseBuilder.Clone().WithSearch("john", "name", "email")
productBuilder := baseBuilder.Clone().WithDateRange("2023-01-01", "2023-12-31")
```

##### `WithPagination(limit, page int) *ClauseBuilder`

Adds pagination to the query.

**Parameters**:
- `limit`: Number of records per page
- `page`: Page number (1-based)

**Example**:
```go
builder := helper.NewClauseBuilder().WithPagination(10, 2) // 10 records, page 2
```

##### `WithSearch(search string, columns ...string) *ClauseBuilder`

Adds search functionality across multiple columns using LIKE operations.

**Parameters**:
- `search`: Search term
- `columns`: Column names to search in

**Example**:
```go
builder := helper.NewClauseBuilder().
    WithSearch("john", "first_name", "last_name", "email")
```

##### `WithDateRange(from, to string) *ClauseBuilder`

Adds date range filtering on the `created_at` column.

**Parameters**:
- `from`: Start date (ISO format)
- `to`: End date (ISO format)

**Example**:
```go
builder := helper.NewClauseBuilder().
    WithDateRange("2023-01-01", "2023-12-31")
```

##### `WithSort(sortBy, sortOrder string) *ClauseBuilder`

Adds sorting to the query.

**Parameters**:
- `sortBy`: Column name to sort by (defaults to "created_at")
- `sortOrder`: Sort direction ("asc" or "desc")

**Example**:
```go
builder := helper.NewClauseBuilder().
    WithSort("name", "asc")
```

##### `Build() []clause.Expression`

Builds and returns the final clause expressions for use with GORM.

**Example**:
```go
clauses := helper.NewClauseBuilder().
    WithPagination(10, 1).
    WithSearch("john", "name", "email").
    WithSort("created_at", "desc").
    Build()

var users []entity.User
db.Clauses(clauses...).Find(&users)
```

#### Complete Usage Example

```go
func (r *userRepository) GetUsers(ctx context.Context, req *entity.GetUsersRequest) ([]entity.User, error) {
    builder := helper.NewClauseBuilder().
        WithPagination(req.Limit, req.Page).
        WithSearch(req.Search, "first_name", "last_name", "email").
        WithDateRange(req.DateFrom, req.DateTo).
        WithSort(req.SortBy, req.SortOrder)

    var users []entity.User
    if err := r.db.Clauses(builder.Build()...).Find(&users).Error; err != nil {
        return nil, err
    }
    
    return users, nil
}
```

### 3. GORM Options (`gorm_option.go`)

**Purpose**: Provides a functional options pattern for flexible and reusable GORM query operations.

#### Key Features

- **Functional Options Pattern**: Composable query building
- **Type Safety**: Generic support for type-safe conditions
- **Transaction Support**: Easy transaction handling
- **Column Selection**: Flexible column selection
- **Condition Building**: Dynamic WHERE clause construction

#### Types

```go
type Opt func(*gorm.DB) *gorm.DB
```

#### Functions

##### `Cols(cols ...string) Opt`

Adds column selection to the query.

**Parameters**:
- `cols`: Column names to select

**Example**:
```go
// Select specific columns
users, err := repo.GetUsers(
    helper.Cols("id", "name", "email", "created_at"),
)
```

##### `Cond[T any](cons ...T) Opt`

Adds WHERE conditions to the query. Multiple conditions are combined with AND.

**Parameters**:
- `cons`: Condition structs or maps

**Example**:
```go
// Using struct conditions
users, err := repo.GetUsers(
    helper.Cond(entity.User{Status: "active"}),
    helper.Cond(entity.User{Role: "admin"}),
)

// Using map conditions
users, err := repo.GetUsers(
    helper.Cond(map[string]interface{}{
        "age > ?": 18,
        "country": "Indonesia",
    }),
)
```

##### `WithTrx(db *gorm.DB) Opt`

Replaces the database connection with a transaction instance.

**Parameters**:
- `db`: Transaction database instance

**Example**:
```go
func (r *userRepository) CreateUserWithProfile(ctx context.Context, user *entity.User, profile *entity.Profile) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        // Use transaction for user creation
        if err := r.CreateUser(ctx, user, helper.WithTrx(tx)); err != nil {
            return err
        }
        
        // Use same transaction for profile creation
        profile.UserID = user.ID
        if err := r.CreateProfile(ctx, profile, helper.WithTrx(tx)); err != nil {
            return err
        }
        
        return nil
    })
}
```

#### Repository Integration

The options are designed to be used with repository methods:

```go
type UserRepository interface {
    GetUsers(ctx context.Context, opts ...helper.Opt) ([]entity.User, error)
    GetUser(ctx context.Context, id string, opts ...helper.Opt) (*entity.User, error)
    CreateUser(ctx context.Context, user *entity.User, opts ...helper.Opt) error
}

func (r *userRepository) GetUsers(ctx context.Context, opts ...helper.Opt) ([]entity.User, error) {
    db := r.db
    for _, opt := range opts {
        db = opt(db)
    }
    
    var users []entity.User
    if err := db.Find(&users).Error; err != nil {
        return nil, err
    }
    
    return users, nil
}
```

## Usage Examples

### Comprehensive Repository Example

```go
func (r *userRepository) SearchUsers(ctx context.Context, req *entity.SearchUsersRequest) (*entity.SearchUsersResponse, error) {
    // Build dynamic query with clause builder
    builder := helper.NewClauseBuilder().
        WithPagination(req.Limit, req.Page).
        WithSearch(req.Query, "first_name", "last_name", "email").
        WithDateRange(req.DateFrom, req.DateTo).
        WithSort(req.SortBy, req.SortOrder)

    // Apply additional options
    opts := []helper.Opt{
        helper.Cols("id", "first_name", "last_name", "email", "status", "created_at"),
    }

    if req.Status != "" {
        opts = append(opts, helper.Cond(entity.User{Status: req.Status}))
    }

    // Execute query
    db := r.db
    for _, opt := range opts {
        db = opt(db)
    }

    var users []entity.User
    if err := db.Clauses(builder.Build()...).Find(&users).Error; err != nil {
        logger := helper.ConstructLogError(ctx, err)
        logger.Error("Failed to search users")
        return nil, err
    }

    // Log successful operation
    logger := helper.ConstructLogInformation(ctx)
    logger.Info("Users searched successfully", 
        log.Int("count", len(users)),
        log.String("query", req.Query),
    )

    return &entity.SearchUsersResponse{
        Users: users,
        Total: len(users),
        Page:  req.Page,
        Limit: req.Limit,
    }, nil
}
```

### Error Handling Example

```go
func (u *userUsecase) CreateUser(ctx context.Context, req *entity.CreateUserRequest) (*entity.User, error) {
    user := &entity.User{
        FirstName: req.FirstName,
        LastName:  req.LastName,
        Email:     req.Email,
    }

    if err := u.userRepo.CreateUser(ctx, user); err != nil {
        // Create detailed error log
        details := []helper.ErrorDetail{
            {Param: "email", Description: req.Email},
            {Param: "operation", Description: "create_user"},
        }

        logger := helper.ConstructLogErrorWithDetails(ctx, err, details)
        logger.Error("Failed to create user in database")
        
        return nil, err
    }

    // Log successful creation
    logger := helper.ConstructLogInformation(ctx)
    logger.Info("User created successfully", 
        log.String("user_id", user.ID),
        log.String("email", user.Email),
    )

    return user, nil
}
```

### Transaction Example with Options

```go
func (u *userUsecase) CreateUserWithProfile(ctx context.Context, req *entity.CreateUserWithProfileRequest) error {
    return u.db.Transaction(func(tx *gorm.DB) error {
        // Create user within transaction
        user := &entity.User{
            FirstName: req.FirstName,
            LastName:  req.LastName,
            Email:     req.Email,
        }

        if err := u.userRepo.CreateUser(ctx, user, helper.WithTrx(tx)); err != nil {
            logger := helper.ConstructLogError(ctx, err)
            logger.Error("Failed to create user in transaction")
            return err
        }

        // Create profile within same transaction
        profile := &entity.Profile{
            UserID:  user.ID,
            Bio:     req.Bio,
            Website: req.Website,
        }

        if err := u.profileRepo.CreateProfile(ctx, profile, helper.WithTrx(tx)); err != nil {
            logger := helper.ConstructLogError(ctx, err)
            logger.Error("Failed to create profile in transaction")
            return err
        }

        logger := helper.ConstructLogInformation(ctx)
        logger.Info("User and profile created successfully", 
            log.String("user_id", user.ID),
        )

        return nil
    })
}
```

## Best Practices

### 1. Error Logging

- Always use structured logging with context
- Include relevant error details and parameters
- Use appropriate caller skip values for accurate stack traces
- Combine with informational logs for operation tracking

### 2. Query Building

- Use clause builder for complex dynamic queries
- Clone builders for reusable base queries
- Combine with GORM options for additional flexibility
- Always validate input parameters before building queries

### 3. GORM Options

- Keep options simple and focused on single responsibilities
- Use transactions consistently across related operations
- Apply column selection to reduce data transfer
- Combine multiple options for complex queries

### 4. Performance Considerations

- Use column selection to reduce database load
- Implement proper pagination for large datasets
- Consider query complexity when chaining multiple options
- Monitor query performance in production

## Testing

### Unit Test Examples

```go
func TestClauseBuilder_WithPagination(t *testing.T) {
    builder := helper.NewClauseBuilder().WithPagination(10, 2)
    clauses := builder.Build()
    
    assert.Len(t, clauses, 1)
    // Verify pagination clause is correctly built
}

func TestBuildErrorLog(t *testing.T) {
    err := errors.New("test error")
    errorLog := helper.BuildErrorLog(err)
    
    assert.Equal(t, "test error", errorLog.Error)
    assert.NotEmpty(t, errorLog.StackTrace)
    assert.Empty(t, errorLog.Detail)
}
```
