# Modular Structure

This repository is organized by feature modules.

## Top-level layout

- `modules/auth`: auth system module
- `modules/book-system`: book system module
- `shared`: shared cross-module packages
- `env`: environment helpers
- `cmd`: command entrypoints

## Module anatomy

Each module follows the same internal structure:

- `internal/domain`: entities and repository contracts
- `internal/app`: use cases, services, and business logic
- `internal/infrastructures`: external adapters (postgres)
- `internal/presentation`: controllers and routes

## Shared package

The shared module contains reusable packages used by multiple modules:

- `shared/pagination`
- `shared/response`
- `shared/cache`
- `shared/database`
- `shared/middleware`

## Request flow

1. Request enters module route in `internal/presentation/routes`
2. Controller validates payload and calls app service
3. Service executes business logic and uses repository interface
4. Repository implementation talks to infrastructure (PostgreSQL/Redis)
5. Controller returns standardized response from `shared/response`
