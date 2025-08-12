# Clean Architecture - Testing Demo

Simple Go project demonstrating:
- Clean architecture layers (entity, repository interface, service)
- Unit testing a service with a manual testify/mock implementation
- How to run tests

## Files
- `entity/post.go` - Post entity
- `repository/repository.go` - Repository interface
- `repository/mock_repository.go` - Manual mock (uses testify/mock)
- `service/post_service.go` - Service implementation
- `service/post_service_test.go` - Tests using the mock

## Run tests
1. Make sure you have Go installed (1.18+).
2. From project root:
   ```
   go mod tidy
   go test ./...
   ```

Note: `go test` will download the testify dependency specified in go.mod.
