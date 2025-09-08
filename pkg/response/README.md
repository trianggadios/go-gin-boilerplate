# Response Package

The `response` package provides a standardized HTTP response structure for APIs, comprehensive error handling, validation error formatting, and configurable error codes. It ensures consistent API responses across your application.

## Features

- **Standardized Response Format**: Consistent JSON response structure
- **Error Registry**: Configurable error codes with details and HTTP status codes
- **Validation Error Handling**: Automatic formatting of validation errors
- **JSON Error Handling**: Detailed JSON parsing error information
- **Functional Options**: Flexible response building with functional options pattern
- **Internationalization**: Support for localized error messages
- **Error Code Extraction**: Utilities to extract error details from standard errors

## Core Components

### ResponseStd Structure

The main response structure for all API responses:

```go
type ResponseStd struct {
    Message  string `json:"message"`           // Response message
    Data     any    `json:"data"`              // Response data
    Error    any    `json:"error,omitempty"`   // Error information (if any)
    Metadata any    `json:"metadata,omitempty"` // Additional metadata
}
```

### Error Response Structure

```go
type ResponseErrorObject struct {
    Code    string                      `json:"code,omitempty"`    // Error code
    Info    string                      `json:"info"`              // Error info/message
    Details []ResponseErrorDetailObject `json:"details"`           // Detailed error info
}

type ResponseErrorDetailObject struct {
    Target      string `json:"target"`      // Field or target that caused error
    Reason      string `json:"reason"`      // Reason for the error
    Description string `json:"description"` // Human-readable description
}
```

### Standard Error Code

```go
type StdErrCode struct {
    error                               // Wrapped error
    errorDetail *StdErrCodeDetail      // Error details
    Code        string                 // Error code
}

type StdErrCodeDetail struct {
    Message     string `json:"message"`     // Error message
    ArgsMessage any    `json:"args"`        // Arguments for templated messages
    HTTPStatus  int    `json:"http_status"` // HTTP status code
}
```

## Usage

### Basic Response Creation

```go
import (
    "context"
    "your-project/pkg/response"
)

// Success response
successResponse := response.NewResponseStd(ctx,
    response.WithMessage("Operation successful"),
    response.WithData(userData),
)

// Response with metadata
responseWithMeta := response.NewResponseStd(ctx,
    response.WithMessage("Users retrieved"),
    response.WithData(users),
    response.WithMetadata(map[string]any{
        "total_count": 150,
        "page":        1,
        "limit":       10,
    }),
)
```

### Error Response Creation

```go
// Standard error response
errorResponse := response.NewResponseStd(ctx,
    response.WithMessage("Operation failed"),
    response.WithError(err),
)

// Custom error response
customErrorResponse := response.NewResponseStd(ctx,
    response.WithMessage("Validation failed"),
    response.WithCustomError(
        "VALIDATION_ERROR",
        "Request validation failed",
        400,
        response.ResponseErrorDetailObject{
            Target:      "email",
            Reason:      "invalid_format",
            Description: "Email format is invalid",
        },
    ),
)
```

## Error Registry Configuration

### Initialize Service Names

```go
func init() {
    response.InitTribeAndServiceName("FINANCE", "USER_API")
}
```

### Load Error Configuration from File

Create an error configuration file `errors.json`:
```json
{
    "FINANCE-USER_API-001001": {
        "message": "User not found",
        "http_status": 404
    },
    "FINANCE-USER_API-001002": {
        "message": "User validation failed",
        "http_status": 400
    },
    "FINANCE-USER_API-001003": {
        "message": "Insufficient permissions",
        "http_status": 403
    }
}
```

Load the configuration:
```go
func init() {
    response.LoadErrorConfigFromFile("./config/errors.json")
}
```

### Load Error Configuration from Struct

```go
func init() {
    errorConfig := map[string]response.StdErrCodeDetail{
        "FINANCE-USER_API-001001": {
            Message:    "User not found",
            HTTPStatus: 404,
        },
        "FINANCE-USER_API-001002": {
            Message:    "User validation failed",
            HTTPStatus: 400,
        },
    }
    response.LoadErrorConfigFromStruct(errorConfig)
}
```

## Standard Error Code Usage

### Creating Standard Errors

```go
import "errors"

// Create a standard error
baseErr := errors.New("database connection failed")
stdErr := response.NewStdErrCode("FINANCE-USER_API-001001", baseErr)

// Use in response
errorResponse := response.NewResponseStd(ctx,
    response.WithMessage("Operation failed"),
    response.WithError(stdErr),
)
```

### Error Extraction Utilities

```go
// Extract HTTP status code
statusCode := response.ExtractStdErrorCodeHttpStatus(err)

// Extract error code
errorCode := response.ExtractStdErrCode(err)

// Extract error message
errorMessage := response.ExtractStdErrCodeMessage(err)

// Extract error details
errorDetail := response.ExtractStdErrCodeDetail(err)

// Extract error arguments
errorArgs := response.ExtractStdErrCodeArgumentMessage(err)
```

## Validation Error Handling

The package automatically handles Go Playground Validator errors:

```go
import "github.com/go-playground/validator/v10"

type CreateUserRequest struct {
    Email string `json:"email" validate:"required,email"`
    Name  string `json:"name" validate:"required,min=2"`
    Age   int    `json:"age" validate:"required,min=18"`
}

func CreateUser(ctx context.Context, req CreateUserRequest) (*response.ResponseStd, error) {
    validate := validator.New()
    if err := validate.Struct(req); err != nil {
        // This will automatically format validation errors
        return response.NewResponseStd(ctx,
            response.WithMessage("Validation failed"),
            response.WithError(err),
        ), nil
    }
    
    // ... create user logic
}
```

**Output for validation errors:**
```json
{
    "message": "Validation failed",
    "error": {
        "code": "FINANCE-USER_API-999999",
        "info": "unknown error occurred",
        "details": [
            {
                "target": "Email",
                "reason": "email",
                "description": "Email must be a valid email address"
            },
            {
                "target": "Name",
                "reason": "min",
                "description": "Name must be at least 2 characters long"
            }
        ]
    }
}
```

## JSON Error Handling

The package handles JSON parsing errors automatically:

```json
{
    "message": "Invalid request format",
    "error": {
        "code": "FINANCE-USER_API-999999",
        "info": "unknown error occurred",
        "details": [
            {
                "target": "user.age",
                "reason": "type data mismatch",
                "description": "expected int, but got string"
            }
        ]
    }
}
```

## Complete Example

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    
    "github.com/gin-gonic/gin"
    "your-project/pkg/response"
)

func init() {
    // Initialize service identification
    response.InitTribeAndServiceName("FINANCE", "USER_API")
    
    // Load error configurations
    response.LoadErrorConfigFromFile("./config/errors.json")
}

type CreateUserRequest struct {
    Email string `json:"email" validate:"required,email"`
    Name  string `json:"name" validate:"required,min=2"`
    Age   int    `json:"age" validate:"required,min=18"`
}

func CreateUserHandler(c *gin.Context) {
    var req CreateUserRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        errorResponse := response.NewResponseStd(c.Request.Context(),
            response.WithMessage("Invalid request format"),
            response.WithError(err),
        )
        c.JSON(http.StatusBadRequest, errorResponse)
        return
    }
    
    // Simulate user creation
    user := map[string]any{
        "id":    1,
        "email": req.Email,
        "name":  req.Name,
        "age":   req.Age,
    }
    
    successResponse := response.NewResponseStd(c.Request.Context(),
        response.WithMessage("User created successfully"),
        response.WithData(user),
        response.WithMetadata(map[string]any{
            "created_at": "2023-10-15T10:30:45Z",
        }),
    )
    
    c.JSON(http.StatusCreated, successResponse)
}

func main() {
    r := gin.Default()
    r.POST("/users", CreateUserHandler)
    r.Run(":8080")
}
```

## Response Examples

### Success Response
```json
{
    "message": "User created successfully",
    "data": {
        "id": 1,
        "email": "user@example.com",
        "name": "John Doe",
        "age": 25
    },
    "metadata": {
        "created_at": "2023-10-15T10:30:45Z"
    }
}
```

### Error Response
```json
{
    "message": "Operation failed",
    "error": {
        "code": "FINANCE-USER_API-001001",
        "info": "User not found",
        "details": []
    }
}
```

### Validation Error Response
```json
{
    "message": "Validation failed",
    "error": {
        "code": "FINANCE-USER_API-999999",
        "info": "unknown error occurred",
        "details": [
            {
                "target": "Email",
                "reason": "required",
                "description": "Email is required"
            }
        ]
    }
}
```

## Best Practices

1. **Initialize Early**: Call `InitTribeAndServiceName()` and load error configurations during application startup
2. **Consistent Error Codes**: Use a consistent naming convention for error codes (TRIBE-SERVICE-XXXXXX)
3. **Meaningful Messages**: Provide clear, user-friendly error messages
4. **HTTP Status Mapping**: Always map error codes to appropriate HTTP status codes
5. **Structured Responses**: Use functional options to build responses consistently
6. **Error Context**: Include relevant context in error details
7. **Localization**: Use locale parameters for internationalized error messages

## Error Code Naming Convention

```
Format: {TRIBE}-{SERVICE}-{ERROR_CODE}
Example: FINANCE-USER_API-001001

Where:
- TRIBE: Business domain (e.g., FINANCE, INVENTORY)
- SERVICE: Specific service (e.g., USER_API, PAYMENT_API)
- ERROR_CODE: 6-digit unique identifier (001001, 001002, etc.)
```

## Dependencies

- `github.com/go-playground/validator/v10`: Struct validation
- `github.com/go-playground/universal-translator`: Internationalization support

## Package Structure

```
pkg/response/
|__ README.md         # This documentation
|__ response.go       # Main response structures and creation functions
|__ error.go          # Error handling, registry, and extraction utilities
|__ options.go        # Functional options and validation error handling
```