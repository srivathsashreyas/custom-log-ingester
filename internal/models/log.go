package models

import "time"

// LogEntry represents a single log entry from an application
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Source    string    `json:"source"`
}

// LogBatch represents a batch of logs from a specific tenant
type LogBatch struct {
	TenantID string     `json:"tenant_id"`
	AppName  string     `json:"app_name"`
	Logs     []LogEntry `json:"logs"`
}

// AgentConfig represents the configuration for the log collection agent
type AgentConfig struct {
	TenantID          string `json:"tenant_id"`
	AppName           string `json:"app_name"`
	IngestionEndpoint string `json:"ingestion_endpoint"`
	LogFilePath       string `json:"log_file_path"`
}

// IngestionResponse represents the response from the ingestion service
type IngestionResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	LogsReceived int    `json:"logs_received"`
}
