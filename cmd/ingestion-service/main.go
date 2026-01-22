package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/custom-log-ingester/internal/models"
)

const (
	defaultPort    = "8080"
	logsDir        = "./ingested_logs"
)

// IngestionService handles log ingestion for multiple tenants
type IngestionService struct {
	logsDir string
	mu      sync.Mutex
}

// NewIngestionService creates a new ingestion service
func NewIngestionService(logsDir string) (*IngestionService, error) {
	// Create logs directory if it doesn't exist
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create logs directory: %w", err)
	}

	return &IngestionService{
		logsDir: logsDir,
	}, nil
}

// HandleIngest handles incoming log batches
func (s *IngestionService) HandleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		sendErrorResponse(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse log batch
	var batch models.LogBatch
	if err := json.Unmarshal(body, &batch); err != nil {
		sendErrorResponse(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if batch.TenantID == "" {
		sendErrorResponse(w, "tenant_id is required", http.StatusBadRequest)
		return
	}

	if len(batch.Logs) == 0 {
		sendErrorResponse(w, "No logs provided", http.StatusBadRequest)
		return
	}

	// Write logs to disk
	if err := s.writeLogs(batch); err != nil {
		log.Printf("Error writing logs for tenant %s: %v", batch.TenantID, err)
		sendErrorResponse(w, "Failed to write logs", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully ingested %d logs for tenant: %s, app: %s", 
		len(batch.Logs), batch.TenantID, batch.AppName)

	// Send success response
	response := models.IngestionResponse{
		Success:      true,
		Message:      "Logs ingested successfully",
		LogsReceived: len(batch.Logs),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// writeLogs writes a batch of logs to disk, organized by tenant
func (s *IngestionService) writeLogs(batch models.LogBatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create tenant directory
	tenantDir := filepath.Join(s.logsDir, batch.TenantID)
	if err := os.MkdirAll(tenantDir, 0755); err != nil {
		return fmt.Errorf("failed to create tenant directory: %w", err)
	}

	// Create or append to log file for this app
	logFileName := fmt.Sprintf("%s.log", batch.AppName)
	if batch.AppName == "" {
		logFileName = "default.log"
	}
	logFilePath := filepath.Join(tenantDir, logFileName)

	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	// Write each log entry
	for _, entry := range batch.Logs {
		logLine := fmt.Sprintf("[%s] [%s] [%s] %s\n",
			entry.Timestamp.Format(time.RFC3339),
			entry.Level,
			entry.Source,
			entry.Message,
		)
		if _, err := file.WriteString(logLine); err != nil {
			return fmt.Errorf("failed to write log entry: %w", err)
		}
	}

	return nil
}

// HandleHealth handles health check requests
func (s *IngestionService) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// HandleListTenants lists all tenants with ingested logs
func (s *IngestionService) HandleListTenants(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(s.logsDir)
	if err != nil {
		sendErrorResponse(w, "Failed to read logs directory", http.StatusInternalServerError)
		return
	}

	tenants := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			tenants = append(tenants, entry.Name())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tenants": tenants,
		"count":   len(tenants),
	})
}

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(models.IngestionResponse{
		Success: false,
		Message: message,
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	service, err := NewIngestionService(logsDir)
	if err != nil {
		log.Fatalf("Failed to create ingestion service: %v", err)
	}

	// Set up routes
	http.HandleFunc("/ingest", service.HandleIngest)
	http.HandleFunc("/health", service.HandleHealth)
	http.HandleFunc("/tenants", service.HandleListTenants)

	log.Printf("==============================================")
	log.Printf("  Multi-Tenant Log Ingestion Service")
	log.Printf("==============================================")
	log.Printf("Starting server on port %s", port)
	log.Printf("Logs will be stored in: %s", logsDir)
	log.Printf("")
	log.Printf("Endpoints:")
	log.Printf("  POST /ingest  - Ingest log batches")
	log.Printf("  GET  /health  - Health check")
	log.Printf("  GET  /tenants - List all tenants")
	log.Printf("==============================================")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
