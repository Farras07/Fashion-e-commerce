# Clean Architecture Refactoring

This document explains the clean architecture structure implemented in the e-commerce project.

## Project Structure

```
├── cmd/                                      # Application entry points
│   ├── main.go                              # Server entry point
│   └── migrate/                             # Database migration utility
│       └── main.go
│
├── internal/                                # Private application code (not imported elsewhere)
│   ├── domain/                              # DOMAIN LAYER (Business Logic)
│   │   ├── entities/                        # Domain models (User, Store, Product)
│   │   │   ├── user.go
│   │   │   ├── store.go
│   │   │   └── product.go
│   │   └── repositories/                    # Repository interfaces (contracts for data access)
│   │       ├── user_repository.go
│   │       ├── store_repository.go
│   │       └── product_repository.go
│   │
│   ├── application/                         # APPLICATION LAYER (Use Cases & Services)
│   │   ├── services/                        # Business logic services
│   │   │   ├── user_service.go
│   │   │   ├── auth_service.go
│   │   │   └── store_service.go
│   │   └── dto/                             # Data Transfer Objects
│   │       ├── user_dto.go
│   │       ├── auth_dto.go
│   │       └── store_dto.go
│   │
│   ├── infrastructure/                      # INFRASTRUCTURE LAYER (External Services)
│   │   ├── persistence/                     # Database implementations
│   │   │   ├── database.go                  # Database connection & initialization
│   │   │   └── postgres/                    # PostgreSQL implementations
│   │   │       ├── user_repository.go
│   │   │       └── store_repository.go
│   │   └── middleware/                      # HTTP middleware
│   │       └── auth_middleware.go
│   │
│   └── presentation/                        # PRESENTATION LAYER (HTTP Interface)
│       ├── handlers/                        # HTTP request handlers
│       │   ├── user_handler.go
│       │   ├── auth_handler.go
│       │   └── store_handler.go
│       ├── http/                            # HTTP utilities
│       │   ├── request.go                   # Request DTOs
│       │   └── response.go                  # Response formatting
│       └── routes/                          # Route definitions
│           └── routes.go
│
├── pkg/                                     # Shared, reusable packages (can be imported elsewhere)
│   └── utils/
│       ├── hashing/
│       │   └── hashing.go                   # Password hashing utilities
│       ├── jwt/
│       │   └── jwt.go                       # JWT token generation & validation
│       └── sanitizer/
│           └── sanitizer.go                 # HTML sanitization utilities
│
├── go.mod                                   # Go module configuration
└── Makefile                                 # Build commands
```

## Architecture Layers Explained

### 1. **Domain Layer** (`internal/domain/`)
- **Purpose**: Contains pure business logic and domain models
- **Responsibility**: Define entities and repository interfaces
- **Independence**: Has zero dependencies on other layers
- **Files**:
  - `entities/`: Core domain models (User, Store, Product)
  - `repositories/`: Interfaces that define how data should be accessed

### 2. **Application Layer** (`internal/application/`)
- **Purpose**: Orchestrates domain logic and coordinates between layers
- **Responsibility**: Implements business use cases using services
- **Dependency**: Depends on domain layer
- **Files**:
  - `services/`: Business logic services that use repositories
  - `dto/`: Data Transfer Objects for request/response handling

### 3. **Infrastructure Layer** (`internal/infrastructure/`)
- **Purpose**: Implements technical concerns and external integrations
- **Responsibility**: Database access, middleware, external service implementations
- **Dependency**: Implements domain repository interfaces
- **Files**:
  - `persistence/`: Database connection and repository implementations
  - `middleware/`: HTTP middleware (authentication, logging, etc.)

### 4. **Presentation Layer** (`internal/presentation/`)
- **Purpose**: Handles HTTP communication
- **Responsibility**: Route handling, request parsing, response formatting
- **Dependency**: Depends on application and infrastructure layers
- **Files**:
  - `handlers/`: HTTP request handlers
  - `http/`: Request/response utilities
  - `routes/`: Route registration and initialization

### 5. **Shared Packages** (`pkg/`)
- **Purpose**: Reusable utilities and cross-cutting concerns
- **Responsibility**: Common functionality like hashing, JWT, sanitization
- **Independence**: Can be used by any layer

## Key Benefits

1. **Separation of Concerns**: Each layer has a single responsibility
2. **Testability**: Easy to unit test services with mock repositories
3. **Independence**: Domain logic is free from framework dependencies
4. **Flexibility**: Easy to swap implementations (e.g., PostgreSQL → MongoDB)
5. **Maintainability**: Clear, organized code structure
6. **Scalability**: Easy to add new features or services

## Dependency Flow

```
Presentation Layer (Handlers & Routes)
        ↓ (depends on)
Application Layer (Services & DTOs)
        ↓ (depends on)
Infrastructure Layer (Database, Middleware)
        ↓ (implements)
Domain Layer (Entities & Interfaces)
        ↓ (uses)
Shared Packages (Utilities)
```

## Usage Examples

### Creating a User

```go
// 1. Layer: Presentation - Handler receives HTTP request
userHandler.CreateUser(c *gin.Context)

// 2. Layer: Application - Service processes business logic
userService.CreateUser(user *entities.User)

// 3. Layer: Infrastructure - Repository persists to database
userRepo.Create(user *entities.User)
```

### Authenticating User

```go
// 1. Layer: Presentation - Auth handler receives login request
authHandler.Login(c *gin.Context)

// 2. Layer: Application - Auth service validates credentials
authService.SignIn(email, password string)

// 3. Layer: Infrastructure - User repo finds user in database
userRepo.FindByEmail(email string)

// 4. Layer: Shared - JWT utility generates token
jwt.GenerateToken(userId, email)
```

## Migration from Old Structure

### Old Structure
```
api/ (controllers + routes mixed)
internal/database/ (models + direct database access)
internal/services/ (service layer without repository pattern)
internal/middleware/
pkg/utils/ (utilities)
```

### New Structure
Clean separation with proper dependency injection and repository pattern:
- Controllers become **Handlers** in presentation layer
- Models become **Entities** in domain layer
- Services now depend on **Repository Interfaces**
- Database access is abstracted in **Infrastructure Layer**

## Next Steps for Further Improvement

1. Add request validation layer
2. Implement error handling middleware
3. Add logging across all layers
4. Create integration tests
5. Add API documentation with Swagger/OpenAPI
6. Implement caching strategy
7. Add rate limiting middleware
