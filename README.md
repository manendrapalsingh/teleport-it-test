# SmartLoad Optimization API

## Quick Start

### Prerequisites
- Go 1.25.4 or later
- Docker and Docker Compose

### Installation
```bash
git clone https://github.com/manendrapalsingh/teleport-it-test.git
cd teleport-it-test
make install-deps
```

## Using Makefile

This project includes a Makefile with common development tasks. Run `make help` to see all available commands:

```bash
make help
```

### Common Commands

#### Development
- `make install-deps` - Install Go dependencies
- `make build` - Build the application
- `make run` - Run the application locally
- `make clean` - Clean build artifacts and test files

#### Testing
- `make test` - Run all tests
- `make test-unit` - Run unit tests only
- `make test-integration` - Run integration tests (requires service to be running)
- `make test-coverage` - Generate HTML test coverage report
- `make test-coverage-text` - Show test coverage in text format

#### Docker
- `make docker-build` - Build Docker image
- `make docker-up` - Start services with Docker Compose
- `make docker-up-build` - Build and start services with Docker Compose
- `make docker-down` - Stop and remove Docker containers
- `make docker-logs` - View Docker logs
- `make docker-restart` - Restart Docker containers

#### Code Quality
- `make fmt` - Format Go code
- `make vet` - Run go vet
- `make lint` - Run linter (requires golangci-lint)
- `make check` - Run formatting and vet checks

#### All-in-One
- `make all` - Clean, install deps, build, and test

## Running the Application

### Using Docker (Recommended)
```bash
make docker-up-build
# → Service will be available at http://localhost:8080
```

Or manually:
```bash
docker compose up --build
```

### Running Locally
```bash
make build
./server
```

Or:
```bash
make run
```

## API Usage

### Health Check
```bash
curl http://localhost:8080/healthz
```

### Example Request
```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
  -H "Content-Type: application/json" \
  -d @sample-request.json
```

## Running Tests

### All Tests
```bash
make test
```

### Unit Tests Only
```bash
make test-unit
```

Or run tests for a specific package:
```bash
go test ./internal/utils/... -v
go test ./internal/api/... -v
go test ./internal/services/optimizer/... -v
go test ./internal/services/cache/... -v
```

### Integration Tests
Integration tests require the service to be running. After starting the service:

```bash
# Using Makefile
make docker-up-build
make test-integration

# Or manually using the test script
./test/integration_test.sh

# Or using go test directly
go test -v -tags=integration -timeout 60s ./test/...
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
Generate test coverage report:
```bash
make test-coverage
# Opens coverage.html in your browser
```

Or view coverage in text format:
```bash
make test-coverage-text
```