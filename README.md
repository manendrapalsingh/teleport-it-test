# SmartLoad Optimization API

## How to run
```bash
git clone https://github.com/manendrapalsingh/teleport-it-test.git
cd teleport-it-test
docker compose up --build
# → Service will be available at http://localhost:8080
```

## Health check
```bash
curl http://localhost:8080/healthz
```

## Example request
```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
  -H "Content-Type: application/json" \
  -d @sample-request.json
```

## Running Tests

### Unit Tests
Run all unit tests:
```bash
go test ./... -v
```

Run tests for a specific package:
```bash
go test ./internal/utils/... -v
go test ./internal/api/... -v
go test ./internal/services/optimizer/... -v
go test ./internal/services/cache/... -v
```

### Integration Tests
Integration tests require the service to be running. After starting the service:

```bash
# Option 1: Using the test script
./test/integration_test.sh

# Option 2: Using go test directly
go test -v -tags=integration -timeout 60s .
```

The integration tests cover:
- Health check endpoint
- Optimize endpoint with various scenarios
- Performance validation (22 orders, <2s requirement)
- Edge cases (empty orders, no feasible combination, etc.)
- Hazmat isolation
- Route compatibility
- Weight/volume constraints

### Test Coverage
To generate test coverage report:
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```