# Installing Go Dependencies

## Quick Installation

Navigate to the backend directory and run:

```bash
cd backend
go mod download
```

Or use `go mod tidy` which will also clean up unused dependencies:

```bash
cd backend
go mod tidy
```

## What These Commands Do

- **`go mod download`**: Downloads all dependencies listed in `go.mod` to your local cache
- **`go mod tidy`**: Adds missing dependencies and removes unused ones based on your code

## Alternative: Let Go Auto-Download

When you run your application with `go run .`, Go will automatically download missing dependencies. However, it's recommended to run `go mod download` or `go mod tidy` first.

## Verify Installation

After running the commands, you should see a `go.sum` file created/updated. This file contains checksums for all dependencies.

## Troubleshooting

If you encounter network issues:

1. Check your internet connection
2. Set Go proxy (if needed):
   ```bash
   export GOPROXY=https://proxy.golang.org,direct
   ```
3. For China users, you might need:
   ```bash
   export GOPROXY=https://goproxy.cn,direct
   ```

## Dependencies in This Project

The project uses:
- `github.com/gorilla/mux` - HTTP router
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/google/uuid` - UUID generation
- `golang.org/x/crypto` - Password hashing (bcrypt)
- `github.com/golang-jwt/jwt/v5` - JWT tokens (if needed later)
- `github.com/joho/godotenv` - Environment variable loading
