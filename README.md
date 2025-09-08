# Go Gin Boilerplate

A production-ready REST API boilerplate built with Go, Gin framework, GORM ORM, and PostgreSQL. This project follows clean architecture principles with proper dependency injection, comprehensive testing, and extensive tooling support.

## Features

- ⚡ **Fast HTTP Server**: Built with Gin web framework
- 🗄️ **Database Integration**: PostgreSQL with GORM ORM
- 🏗️ **Clean Architecture**: Separation of concerns with repository, usecase, and delivery layers
- 📦 **Dependency Injection**: Modular and testable code structure
- 🔧 **Configuration Management**: YAML-based configuration with Viper
- 📝 **Structured Logging**: Multiple logging options (Zap, slog) with file rotation
- 🧪 **Testing**: Unit tests with mocks and coverage reports
- 🔄 **Database Migrations**: golang-migrate integration
- 📊 **Monitoring**: Health checks and metrics
- 🐳 **Docker Support**: Containerization with Docker Compose
- 🛠️ **Development Tools**: Comprehensive Makefile with development commands
- ☁️ **Cloud Storage**: Google Cloud Storage integration
- 📈 **Performance**: Optimized for production with graceful shutdown
- 📋 **API Documentation**: Auto-generated Swagger/OpenAPI documentation
- 🧪 **Comprehensive Testing**: Unit tests for HTTP handlers with mocks

## Project Structure

```
├── cmd/
│   └── api/                    # Application entry point
│       ├── app/                # Application initialization
│       └── main.go             # Main application file
├── configs/                    # Configuration files
├── database/
│   └── migration/              # Database migration files
├── internal/
│   ├── config/                 # Configuration handling
│   ├── delivery/
│   │   └── http/               # HTTP handlers (controllers)
│   ├── entity/                 # Domain entities
│   ├── provider/               # External service providers
│   ├── repository/             # Data access layer
│   └── usecase/                # Business logic layer
└── pkg/                        # Shared packages
    ├── appcfg/                 # Application configuration
    ├── db/                     # Database utilities
    ├── log/                    # Logging utilities
    └── response/               # Response utilities
```

## Quick Start

### Prerequisites

- Go 1.25+
- PostgreSQL 12+
- Make (optional, for using Makefile commands)

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/trianggadios/go-gin-boilerplate.git
   cd go-gin-boilerplate
   ```

2. **Setup development environment:**
   ```bash
   make setup
   ```

3. **Configure the application:**
   ```bash
   cp configs/config.yml.example configs/config.yml
   # Update configs/config.yml with your database credentials
   ```

4. **Install development tools:**
   ```bash
   make install-tools
   ```

5. **Run database migrations:**
   ```bash
   make migrate-up
   ```

6. **Start the development server:**
   ```bash
   make dev
   ```

The API will be available at `http://localhost:8080`

## Configuration

The application uses YAML configuration files located in the `configs/` directory. Copy `config.yml.example` to `config.yml` and adjust the settings:

```yaml
app:
  name: "gin-boilerplate-api"
  version: "V1"
  env: "DEVELOPMENT"
  port: "8080"

postgresql:
  host: "localhost"
  port: 5432
  name: "gin-boilerplate"
  user: "postgres"
  pass: ""
```

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Users
- `GET /api/v1/user` - Get all users with pagination
- `POST /api/v1/user` - Create a new user
- `GET /api/v1/user/:id` - Get user by ID
- `PUT /api/v1/user/:id` - Update user by ID
- `DELETE /api/v1/user/:id` - Delete user by ID

### API Documentation
- `GET /swagger/index.html` - Interactive Swagger/OpenAPI documentation

## Development

### Available Make Commands

```bash
# Development
make dev                    # Run with hot reload
make run                    # Run application
make build                  # Build application

# Testing
make test                   # Run all tests
make test-coverage          # Run tests with coverage
make benchmark              # Run benchmarks

# Code Quality
make lint                   # Run linter
make fmt                    # Format code
make vet                    # Run go vet

# Database
make migrate-up             # Run migrations
make migrate-down           # Rollback migration
make migrate-create name=X  # Create new migration

# Docker
make docker-build           # Build Docker image
make docker-compose-up      # Start with docker-compose

# Swagger Documentation
make swagger-generate       # Generate Swagger docs
make swagger-serve          # Serve with Swagger UI
make swagger-clean          # Clean generated docs
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run only unit tests
make test-unit
```

### Database Migrations

```bash
# Create a new migration
make migrate-create name=create_users_table

# Run migrations
make migrate-up

# Rollback last migration
make migrate-down

# Check migration status
make migrate-status
```

### API Documentation

This project uses Swagger/OpenAPI for comprehensive API documentation:

```bash
# Generate Swagger documentation
make swagger-generate

# View documentation
make swagger-serve
# Then visit http://localhost:8080/swagger/index.html

# Clean generated documentation files
make swagger-clean
```

The Swagger documentation includes:
- All API endpoints with detailed descriptions
- Request/response schemas
- Example payloads
- Error response codes
- Interactive API testing interface

### Testing HTTP Handlers

The project includes comprehensive unit tests for HTTP handlers:

```bash
# Run handler tests specifically
go test ./internal/delivery/http/... -v

# Run tests with coverage for HTTP layer
go test ./internal/delivery/http/... -cover -v

# Run all tests including benchmarks
make test
make benchmark
```

Test features:
- Mock implementations of use cases
- Complete request/response validation
- Edge case testing (invalid IDs, malformed JSON)
- Benchmark tests for performance
- HTTP status code validation

## Deployment

### Docker

1. **Build the Docker image:**
   ```bash
   make docker-build
   ```

2. **Run with Docker Compose:**
   ```bash
   make docker-compose-up
   ```

### Production Build

```bash
make build-prod
```

## Architecture

This project follows **Clean Architecture** principles:

- **Entities** (`internal/entity/`): Core business models
- **Use Cases** (`internal/usecase/`): Business logic and application rules
- **Repository** (`internal/repository/`): Data access abstraction
- **Delivery** (`internal/delivery/`): External interfaces (HTTP handlers)
- **Providers** (`internal/provider/`): External service integrations

### Dependency Flow
```
Delivery → UseCase → Repository → Database
         ↓
      External Services
```

## Technologies Used

- **Framework**: Gin-Gonic v1.10.1
- **ORM**: GORM v1.30.1
- **Database**: PostgreSQL
- **Configuration**: Viper v1.20.1
- **Logging**: Zap v1.27.0
- **Testing**: Testify v1.11.0
- **Documentation**: Swagger/OpenAPI with Swaggo
- **Cloud Storage**: Google Cloud Storage
- **Validation**: go-playground/validator v10.27.0
- **JSON**: json-iterator for high-performance JSON processing
- **HTTP Client**: Built-in net/http with context support

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/new-feature`)
3. Commit your changes (`git commit -am 'Add new feature'`)
4. Push to the branch (`git push origin feature/new-feature`)
5. Create a Pull Request

### Code Quality

Before submitting a PR, ensure your code passes all quality checks:

```bash
make qa  # Runs fmt, vet, lint, and test
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions, please open an issue in the GitHub repository.
