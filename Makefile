.PHONY: build run-service run-apps run-agents clean help

# Build all binaries
build:
	@echo "Building all binaries..."
	@mkdir -p bin
	go build -o bin/ingestion-service ./cmd/ingestion-service/
	go build -o bin/agent ./cmd/agent/
	go build -o bin/ecommerce-api ./cmd/mock-apps/ecommerce-api/
	go build -o bin/auth-service ./cmd/mock-apps/auth-service/
	go build -o bin/payment-gateway ./cmd/mock-apps/payment-gateway/
	@echo "Build complete! Binaries in ./bin/"

# Run the ingestion service
run-service:
	@echo "Starting ingestion service on port 8080..."
	go run ./cmd/ingestion-service/

# Run all mock apps to generate logs
run-apps:
	@echo "Running mock apps to generate logs..."
	@echo ""
	@echo "=== E-Commerce API ===" 
	@cd cmd/mock-apps/ecommerce-api && go run main.go
	@echo ""
	@echo "=== Auth Service ==="
	@cd cmd/mock-apps/auth-service && go run main.go
	@echo ""
	@echo "=== Payment Gateway ==="
	@cd cmd/mock-apps/payment-gateway && go run main.go
	@echo ""
	@echo "All mock apps completed. Log files generated."

# Run agents to push logs to ingestion service
run-agents:
	@echo "Running agents to push logs..."
	@echo ""
	@echo "=== E-Commerce API Agent ==="
	@cd cmd/mock-apps/ecommerce-api && go run ../../agent/main.go -config config.json
	@echo ""
	@echo "=== Auth Service Agent ==="
	@cd cmd/mock-apps/auth-service && go run ../../agent/main.go -config config.json
	@echo ""
	@echo "=== Payment Gateway Agent ==="
	@cd cmd/mock-apps/payment-gateway && go run ../../agent/main.go -config config.json
	@echo ""
	@echo "All agents completed."

# Clean up generated files
clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -rf ingested_logs/
	rm -f cmd/mock-apps/ecommerce-api/app.log
	rm -f cmd/mock-apps/auth-service/app.log
	rm -f cmd/mock-apps/payment-gateway/app.log
	@echo "Clean complete."

# Show help
help:
	@echo "Multi-Tenant Log Ingestion Service"
	@echo ""
	@echo "Usage:"
	@echo "  make build        - Build all binaries"
	@echo "  make run-service  - Start the ingestion service"
	@echo "  make run-apps     - Run mock apps to generate logs"
	@echo "  make run-agents   - Run agents to push logs to service"
	@echo "  make clean        - Remove generated files"
	@echo ""
	@echo "Workflow:"
	@echo "  1. make run-service  (in terminal 1)"
	@echo "  2. make run-apps     (in terminal 2)"
	@echo "  3. make run-agents   (in terminal 2)"
	@echo "  4. Check ingested_logs/ directory"
