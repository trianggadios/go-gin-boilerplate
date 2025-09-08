# Validator Package

A comprehensive validation package for Go Gin applications with custom validators, internationalization support, and field overrides.

## Features

- **Custom Validators**: Extendable validation rules beyond the standard ones
- **Internationalization**: Support for multiple languages (English and Indonesian)
- **Field Overrides**: Use JSON tag names for validation error messages
- **Context Integration**: Easy integration with Gin context for translator access

## Files Overview

- `validator.go`: Main validator configuration and registration functions
- `custom_validation.go`: Custom validation rule implementations
- `custom_translation.go`: Translation functions for validation messages

## Installation

This package uses the following dependencies:
```go
import (
    "github.com/go-playground/validator/v10"
    ut "github.com/go-playground/universal-translator"
)
```

## Usage

### Basic Setup

```go
import (
    "github.com/go-playground/validator/v10"
    ut "github.com/go-playground/universal-translator"
    "your-project/pkg/validator"
)

// Initialize validator
v := validator.New()

// Register custom features
validator.RegisterOverrideTagKey(v)
validator.RegisterCustomValidations(v)

// For translations (if using universal translator)
trans := ut.New(en.New(), id.New())
validator.RegisterCustomTranslations(v, trans)
```

### Field Override

The package automatically uses JSON field names in validation error messages:

```go
type User struct {
    Email string `json:"email" validate:"required,email_custom"`
    Name  string `json:"full_name" validate:"required"`
}
```

Instead of showing "Email" in error messages, it will show "email" (from the JSON tag).

### Custom Validators

#### Email Custom Validator

A custom email validation with regex pattern matching:

```go
type User struct {
    Email string `json:"email" validate:"email_custom"`
}
```

The `email_custom` validator uses the pattern: `^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`

### Internationalization

The package supports multiple languages for validation error messages:

#### English
```
"email should be in valid format"
```

#### Indonesian
```
"email harus berupa format yang valid"
```

### Context Integration

Get translator from Gin context:

```go
import (
    "github.com/gin-gonic/gin"
    "your-project/pkg/validator"
)

func handler(c *gin.Context) {
    trans := validator.GetTranslatorFromCtx(c.Request.Context())
    if trans != nil {
        // Use translator for validation error messages
    }
}
```

## API Reference

### Functions

#### `RegisterOverrideTagKey(validator *validator.Validate)`
Registers a function to override field names with JSON tag values in error messages.

#### `RegisterCustomValidations(validator *validator.Validate)`
Registers all custom validation rules with the validator instance.

#### `RegisterCustomTranslations(validator *validator.Validate, trans *ut.UniversalTranslator)`
Registers custom translations for validation error messages in supported languages.

#### `GetTranslatorFromCtx(c context.Context) ut.Translator`
Retrieves the translator instance from the given context. Returns `nil` if not found.

### Constants

#### `TranslatorKey`
Context key used to store and retrieve the translator instance.

## Custom Validators

### email_custom
Validates email format using regex pattern matching.

**Usage**: `validate:"email_custom"`

**Pattern**: `^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`

## Supported Languages

- **English** (`en`)
- **Indonesian** (`id`)

## Examples

### Complete Setup Example

```go
package main

import (
    "context"
    "fmt"
    
    "github.com/gin-gonic/gin"
    "github.com/go-playground/locales/en"
    "github.com/go-playground/locales/id"
    ut "github.com/go-playground/universal-translator"
    "github.com/go-playground/validator/v10"
    
    customValidator "your-project/pkg/validator"
)

type UserRequest struct {
    Email    string `json:"email" validate:"required,email_custom"`
    FullName string `json:"full_name" validate:"required,min=2"`
}

func main() {
    // Setup validator
    v := validator.New()
    customValidator.RegisterOverrideTagKey(v)
    customValidator.RegisterCustomValidations(v)
    
    // Setup translator
    en := en.New()
    id := id.New()
    uni := ut.New(en, id, en)
    customValidator.RegisterCustomTranslations(v, uni)
    
    r := gin.Default()
    
    r.POST("/user", func(c *gin.Context) {
        var req UserRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(400, gin.H{"error": err.Error()})
            return
        }
        
        // Get translator from context
        trans := customValidator.GetTranslatorFromCtx(c.Request.Context())
        
        if err := v.Struct(req); err != nil {
            if trans != nil {
                // Translate validation errors
                errs := err.(validator.ValidationErrors)
                translated := errs.Translate(trans)
                c.JSON(400, gin.H{"errors": translated})
                return
            }
            c.JSON(400, gin.H{"error": err.Error()})
            return
        }
        
        c.JSON(200, gin.H{"message": "User valid"})
    })
    
    r.Run(":8080")
}
```

### Error Response Examples

**English Error Response**:
```json
{
    "errors": {
        "email": "email should be in valid format",
        "full_name": "full_name is a required field"
    }
}
```

**Indonesian Error Response**:
```json
{
    "errors": {
        "email": "email harus berupa format yang valid",
        "full_name": "full_name wajib diisi"
    }
}
```

## Contributing

To add new custom validators:

1. Add the validation function in `custom_validation.go`
2. Register it in the `RegisterCustomValidations` function in `validator.go`
3. Add translations in `custom_translation.go`
4. Update the translations registration in `RegisterCustomTranslations` function
