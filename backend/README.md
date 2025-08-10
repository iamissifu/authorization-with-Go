## Taskify Backend in Golang

### Prerequisites
- Install Postgresql
- Setup these vars appropriately based on your environment
```
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=taskmanager
export DB_PASSWORD=${DB_PASSWORD}
export DB_NAME=taskmanager
export JWT_SECRET=${JWT_SECRET}
```
```

### Install all dependencies
```
go mod tidy
go mod download
```

### Start Task Manager
```
go run main.go
```

---

## Architectural and Design Decisions

### 1. Authentication & Authorization
- **JWT-based Authentication:**
  - All endpoints (except registration/login/refresh) require a valid JWT access token.
  - JWT tokens include user ID, role, and permissions for stateless authorization.
- **Role & Permission System:**
  - Roles (e.g., user, admin) and permissions (e.g., task:create) are managed in dedicated tables.
  - Users are assigned roles via a join table (`user_roles`).
  - Roles are mapped to permissions via `role_permissions`.
  - On registration, users are assigned the default `user` role.
  - On login, the user's role and permissions are embedded in the JWT for efficient access control.
- **Middleware:**
  - `AuthRequired` middleware validates JWTs and injects user info into the request context.
  - `RequirePermission` middleware enforces fine-grained, permission-based access to endpoints.

### 2. Database Structure
- **PostgreSQL** is used for relational data storage.
- **Key Tables:**
  - `users`, `roles`, `permissions`, `user_roles`, `role_permissions`, `tokens`, `tasks`
  - All tables use UUIDs as primary keys for security and scalability.
- **Migrations:**
  - All schema changes and seed data are managed via SQL migration files in `database-migrations/migrations`.

### 3. Security
- **Password Hashing:**
  - User passwords are hashed using bcrypt before storage.
- **SQL Injection Prevention:**
  - All database queries use parameterized statements or GORM query builder methods.
  - Vulnerable code is commented and documented for educational purposes only.
- **Token Security:**
  - JWTs are signed with a secret from environment variables.
  - Refresh tokens are stored in the database and are single-use.

### 4. Extensibility & Maintainability
- **Modular Structure:**
  - Handlers, services, models, and utilities are organized in separate packages for clarity and testability.
- **Service Layer:**
  - All business logic is encapsulated in service interfaces and implementations.
- **Migration-Driven:**
  - Database schema and seed data are versioned and repeatable.
- **Postman Collection:**
  - A ready-to-use Postman collection is provided for API testing and onboarding.

### 5. API Design
- **RESTful Endpoints:**
  - CRUD operations for users and tasks.
  - Auth endpoints for registration, login, and token refresh.
- **Error Handling:**
  - Consistent JSON error responses with appropriate HTTP status codes.

### 6. Future Guidance
- To add new roles or permissions, update the migration and seed files.
- To extend authorization, add new permissions and use `RequirePermission` middleware.
- For additional resources, follow the established modular and migration-driven patterns.

---

