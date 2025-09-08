# Go Gin Boilerplate - Build & Deployment

This directory contains all the necessary files for building, containerizing, and deploying the Go Gin Boilerplate application using Docker and Docker Compose.

## Overview

The build directory provides a complete containerization solution with multi-stage Docker builds, database setup, and development/production deployment configurations.

## Directory Structure

```
build/
├── docker-compose.yml          # Main Docker Compose configuration
├── Dockerfile                  # Multi-stage build for the Go application
├── Dockerfile.migrate          # Database migration container
├── migrate-entrypoint.sh       # Migration execution script
├── init-scripts/               # PostgreSQL initialization scripts
│   └── 01-init-db.sql         # Database initialization SQL
└── README.md                   # This documentation
```

## Services Configuration

### 1. PostgreSQL Database (`postgres`)

**Purpose**: Primary database service for the application

**Configuration**:
- **Image**: `postgres:15-alpine`
- **Database**: `gin-boilerplate`
- **Username**: `postgres`
- **Password**: `postgres-gin-boilerplate`
- **Port**: `5432`
- **Timezone**: `Asia/Jakarta`

**Features**:
- Persistent data storage with named volumes
- Health checks for service readiness
- Automatic initialization scripts execution
- Extensions: `uuid-ossp`, `pgcrypto`

**Data Persistence**:
```bash
# Volume mapping
postgres_data:/var/lib/postgresql/data
```

### 2. Redis Cache (`redis`)

**Purpose**: Caching layer for improved performance

**Configuration**:
- **Image**: `redis:7-alpine`
- **Port**: `6379`
- **Data Persistence**: `redis_data` volume

**Features**:
- Health checks with `redis-cli ping`
- Persistent storage for cache data
- Alpine-based for minimal footprint

### 3. Go API Application (`api`)

**Purpose**: Main application service

**Configuration**:
- **Build Context**: Multi-stage Docker build
- **Port**: `8080`
- **Dependencies**: PostgreSQL and Redis services

**Environment Variables**:
```bash
APP_ENV=DEVELOPMENT
DB_HOST=postgres
DB_PORT=5432
DB_NAME=gin-boilerplate
DB_USER=postgres
DB_PASSWORD=postgres-gin-boilerplate
REDIS_HOST=redis
REDIS_PORT=6379
```

**Health Checks**:
- Endpoint: `http://localhost:8080/health`
- Interval: 30s, Timeout: 10s, Retries: 3

### 4. Database Migration (`migrate`)

**Purpose**: Automated database schema management

**Configuration**:
- **Profile**: `tools` (optional service)
- **Dependencies**: PostgreSQL service
- **Migration Path**: `/migrations`

**Usage**:
```bash
# Run migrations only
docker-compose --profile tools up migrate
```

### 5. pgAdmin (`pgadmin`)

**Purpose**: Database administration interface (development only)

**Configuration**:
- **Profile**: `development`
- **Port**: `8081`
- **Default Credentials**: `admin@gin-boilerplate.local` / `admin123`

**Usage**:
```bash
# Start with pgAdmin
docker-compose --profile development up
```

## Docker Build Process

### Main Application Dockerfile

The `Dockerfile` uses a **multi-stage build** approach for optimal image size and security:

#### Stage 1: Builder
```dockerfile
FROM golang:1.25-alpine AS builder
```
- Downloads Go dependencies
- Compiles the application with optimization flags
- Creates a statically linked binary

#### Stage 2: Runtime
```dockerfile
FROM alpine:latest
```
- Uses minimal Alpine Linux base image
- Adds only necessary runtime dependencies
- Creates non-root user for security
- Configures timezone and health checks

### Migration Dockerfile

The `Dockerfile.migrate` provides database migration capabilities:
- Based on `migrate/migrate` image
- Executes migration scripts automatically
- Waits for database availability before running

## Quick Start

### Prerequisites
- Docker 20.10+
- Docker Compose 2.0+

### Basic Usage

1. **Start all services**:
   ```bash
   cd cmd/go-gin-boilerplate/build
   docker-compose up -d
   ```

2. **View logs**:
   ```bash
   docker-compose logs -f api
   ```

3. **Stop services**:
   ```bash
   docker-compose down
   ```

### Development Mode

Start with development tools (including pgAdmin):
```bash
docker-compose --profile development up -d
```

**Access Points**:
- API: http://localhost:8080
- Swagger Documentation: http://localhost:8080/swagger/index.html
- pgAdmin: http://localhost:8081

### Production Mode

For production deployment:
```bash
docker-compose up -d postgres redis api
```

## Database Management

### Running Migrations

```bash
# Run database migrations
docker-compose --profile tools up migrate

# Force migration to specific version
docker-compose --profile tools run --rm migrate \
  migrate -path /migrations -database "postgres://postgres:postgres-gin-boilerplate@postgres:5432/gin-boilerplate?sslmode=disable" force 1
```

### Database Initialization

The PostgreSQL container automatically runs initialization scripts from `init-scripts/`:

1. **01-init-db.sql**: Sets up timezone, extensions, and permissions
2. Custom scripts can be added with naming convention: `##-name.sql`

### Backup and Restore

```bash
# Create backup
docker-compose exec postgres pg_dump -U postgres gin-boilerplate > backup.sql

# Restore backup
docker-compose exec -T postgres psql -U postgres gin-boilerplate < backup.sql
```

## Environment Configuration

### Environment Variables

Key environment variables for Docker deployment:

```bash
# Application
APP_ENV=DEVELOPMENT|PRODUCTION
APP_PORT=8080

# Database
DB_HOST=postgres
DB_PORT=5432
DB_NAME=gin-boilerplate
DB_USER=postgres
DB_PASSWORD=postgres-gin-boilerplate

# Redis
REDIS_HOST=redis
REDIS_PORT=6379

# Timezone
TZ=Asia/Jakarta
```

### Configuration Override

The application configuration can be overridden using environment variables or by mounting custom config files:

```yaml
# In docker-compose.yml
volumes:
  - ../../../configs:/app/configs:ro  # Mount config directory
```

## Network Architecture

### Service Communication

All services communicate through a dedicated Docker network:

```yaml
networks:
  gin-boilerplate-network:
    driver: bridge
    name: gin-boilerplate-network
```

**Service Connectivity**:
```
api ←→ postgres (port 5432)
api ←→ redis (port 6379)
migrate ←→ postgres (port 5432)
pgadmin ←→ postgres (port 5432)
```

### External Access

**Exposed Ports**:
- `8080`: API application
- `5432`: PostgreSQL (for external database clients)
- `6379`: Redis (for external Redis clients)
- `8081`: pgAdmin (development profile only)

## Health Monitoring

### Service Health Checks

All services include comprehensive health checks:

1. **PostgreSQL**: `pg_isready` command
2. **Redis**: `redis-cli ping` command
3. **API**: HTTP health endpoint (`/health`)

### Health Check Configuration

```yaml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U postgres -d gin-boilerplate"]
  interval: 10s
  timeout: 5s
  retries: 5
  start_period: 10s
```

### Monitoring Commands

```bash
# Check service health status
docker-compose ps

# View health check logs
docker inspect gin-boilerplate-postgres --format='{{json .State.Health}}'
```

## Troubleshooting

### Common Issues

1. **Port conflicts**:
   ```bash
   # Check if ports are already in use
   netstat -tulpn | grep :5432
   
   # Change ports in docker-compose.yml if needed
   ```

2. **Database connection refused**:
   ```bash
   # Check PostgreSQL logs
   docker-compose logs postgres
   
   # Verify database is ready
   docker-compose exec postgres pg_isready -U postgres
   ```

3. **Migration failures**:
   ```bash
   # Check migration logs
   docker-compose --profile tools logs migrate
   
   # Manual migration execution
   docker-compose exec postgres psql -U postgres -d gin-boilerplate
   ```

4. **Application startup issues**:
   ```bash
   # Check application logs
   docker-compose logs api
   
   # Verify configuration
   docker-compose exec api cat /app/configs/config.yml
   ```

### Debug Mode

Enable debug logging:
```bash
# Set environment variable
echo "LOG_LEVEL=debug" >> .env
docker-compose up -d api
```

### Service Dependencies

Services start in the correct order due to dependency configuration:
```
1. postgres (with health check)
2. redis (with health check)
3. api (depends on postgres and redis health)
4. migrate (depends on postgres health)
```

## Security Considerations

### Container Security

1. **Non-root user**: API runs as non-privileged user
2. **Minimal base image**: Alpine Linux for reduced attack surface
3. **Static binary**: No dynamic dependencies in final image
4. **Health checks**: Automatic service monitoring

### Database Security

1. **Strong passwords**: Use complex passwords in production
2. **Network isolation**: Services communicate through dedicated network
3. **SSL/TLS**: Configure SSL for production deployments
4. **Limited permissions**: Database users with minimal required privileges

### Production Recommendations

```bash
# Use secrets management
docker secret create db_password /path/to/password/file

# Enable SSL/TLS
SSL_MODE=require

# Use specific image tags
postgres:15.4-alpine  # instead of postgres:15-alpine
```

## Performance Optimization

### Database Performance

```yaml
# PostgreSQL optimization
environment:
  POSTGRES_INITDB_ARGS: >-
    --data-checksums
    --wal-segsize=32
command: >
  postgres
  -c shared_preload_libraries=pg_stat_statements
  -c max_connections=200
  -c shared_buffers=256MB
  -c effective_cache_size=1GB
```

### Application Performance

1. **Resource limits**:
   ```yaml
   deploy:
     resources:
       limits:
         cpus: '0.50'
         memory: 512M
   ```

2. **Build optimization**: Multi-stage builds reduce image size
3. **Health checks**: Prevent traffic to unhealthy containers

## Deployment Strategies

### Development Deployment

```bash
# Full development stack
docker-compose --profile development up -d

# With file watching (if using air)
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up
```

### Production Deployment

```bash
# Production services only
docker-compose up -d postgres redis api

# With resource constraints
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

### CI/CD Integration

```bash
# Build and test
docker-compose build
docker-compose --profile tools up migrate
docker-compose up -d
docker-compose exec api go test ./...

# Cleanup
docker-compose down -v
```

## Maintenance Tasks

### Regular Maintenance

```bash
# Update images
docker-compose pull
docker-compose up -d

# Cleanup unused resources
docker system prune -a

# Backup database
docker-compose exec postgres pg_dump -U postgres gin-boilerplate | gzip > backup_$(date +%Y%m%d).sql.gz
```

### Log Management

```bash
# View logs with timestamps
docker-compose logs -t -f

# Limit log size
docker-compose --log-opt max-size=10m --log-opt max-file=3 up
```
