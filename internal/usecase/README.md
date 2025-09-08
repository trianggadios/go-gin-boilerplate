# Usecase Layer

The usecase layer implements the business logic of the application following Clean Architecture principles. This layer orchestrates the flow of data to and from entities, and applies business rules.

## Overview

The usecase layer serves as an intermediary between the delivery layer (handlers) and the repository layer. It contains the business logic and use cases that define what the application can do.

## Structure

```
usecase/
|__ README.md           # This documentation
   |__ mocks/             # Mock implementations for testing
      |__ UserRepository.go
|__ user.go            # User business logic implementation
|__ user_test.go       # Unit tests for user usecase
```

## Architecture Pattern

This layer follows the **Repository Pattern** and **Dependency Injection** principles:

- **Interfaces**: Define contracts for repository dependencies
- **Structs**: Implement business logic using repository interfaces
- **Constructor Functions**: Create usecase instances with injected dependencies

## User Usecase

### Interface Definition

```go
type UserRepository interface {
    FindByID(ctx context.Context, id int) (entity.User, error)
    // Additional methods can be uncommented as needed:
    // FindByEmail(ctx context.Context, email string) (entity.User, error)
    // FindList(ctx context.Context) ([]entity.User, error)
    // Save(ctx context.Context, data *entity.User) error
    // Update(ctx context.Context, data entity.User) (int, error)
    // Delete(ctx context.Context, id int) (int, error)
}
```

### Implementation

The `userUsecase` struct implements business logic for user-related operations:

```go
type userUsecase struct {
    userRepo UserRepository
}
```

#### Constructor

```go
func NewUserUsecase(userRepo UserRepository) *userUsecase
```

Creates a new user usecase instance with the provided repository dependency.

#### Methods

##### FindByID

```go
func (u userUsecase) FindByID(ctx context.Context, id int) (entity.User, error)
```

Retrieves a user by their ID. This method:
- Delegates to the repository layer for data retrieval
- Handles error propagation
- Can be extended with additional business logic (validation, transformation, etc.)

## Testing

### Unit Tests

The usecase layer includes comprehensive unit tests using:
- **testify/assert**: For assertions
- **testify/mock**: For mocking dependencies
- **Table-driven tests**: For testing multiple scenarios

### Test Coverage

Current test scenarios for `FindByID`:
- Success: User found
- Error: User not found  
- Error: Database connection error
- Success: User found with zero ID
- Context cancellation handling

### Mock Generation

Mocks are generated using mockery and stored in the `mocks/` directory:

```bash
# Generate mocks
mockery
```

## Usage Example

```go
// In your handler or main function
userRepo := repository.NewUserRepository(db)
userUsecase := usecase.NewUserUsecase(userRepo)

// Use the usecase
ctx := context.Background()
user, err := userUsecase.FindByID(ctx, 1)
if err != nil {
    // Handle error
    return err
}

// Use the user data
fmt.Printf("User: %+v\n", user)
```

## Best Practices

### 1. Context Propagation
Always pass context through all usecase methods for:
- Request tracing
- Timeout handling
- Cancellation support

### 2. Error Handling
- Propagate repository errors appropriately
- Add business logic validation errors when needed
- Use meaningful error messages

### 3. Business Logic
- Keep business rules in the usecase layer
- Avoid direct database queries in usecases
- Use repository interfaces for data access

### 4. Testing
- Mock all external dependencies
- Test both success and error scenarios
- Use table-driven tests for comprehensive coverage
- Test context cancellation scenarios

## Adding New Usecases

To add a new usecase:

1. **Define Repository Interface**
   ```go
   type EntityRepository interface {
       // Define required methods
   }
   ```

2. **Create Usecase Struct**
   ```go
   type entityUsecase struct {
       entityRepo EntityRepository
   }
   ```

3. **Implement Constructor**
   ```go
   func NewEntityUsecase(entityRepo EntityRepository) *entityUsecase {
       return &entityUsecase{entityRepo: entityRepo}
   }
   ```

4. **Implement Business Logic Methods**
   ```go
   func (e entityUsecase) MethodName(ctx context.Context, params...) (result, error) {
       // Business logic implementation
   }
   ```

5. **Write Unit Tests**
   - Create `entity_test.go`
   - Generate mocks for repository interface
   - Write comprehensive test cases

## Dependencies

- `context`: For request context handling
- `gorm.io/gorm`: For entity definitions (via internal/entity)
- `github.com/stretchr/testify`: For testing utilities

## Future Enhancements

The commented methods in `UserRepository` interface suggest planned features:
- User authentication (FindByEmail)
- User listing (FindList)
- User creation (Save)
- User updates (Update)
- User deletion (Delete)

These can be implemented as business requirements evolve.