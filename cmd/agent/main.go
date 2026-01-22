package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/custom-log-ingester/internal/models"
)

// Agent collects logs from a file and pushes them to the ingestion service
type Agent struct {
	config models.AgentConfig
	client *http.Client
}

// NewAgent creates a new log collection agent
func NewAgent(config models.AgentConfig) *Agent {
	return &Agent{
		config: config,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// LoadConfig loads the agent configuration from a JSON file
func LoadConfig(configPath string) (models.AgentConfig, error) {
	var config models.AgentConfig

	file, err := os.Open(configPath)
	if err != nil {
		return config, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return config, fmt.Errorf("failed to parse config: %w", err)
	}

	// Validate required fields
	if config.TenantID == "" {
		return config, fmt.Errorf("tenant_id is required in config")
	}
	if config.IngestionEndpoint == "" {
		return config, fmt.Errorf("ingestion_endpoint is required in config")
	}
	if config.LogFilePath == "" {
		return config, fmt.Errorf("log_file_path is required in config")
	}

	return config, nil
}

// CollectLogs reads logs from the configured file
func (a *Agent) CollectLogs() ([]models.LogEntry, error) {
	file, err := os.Open(a.config.LogFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	var entries []models.LogEntry
	scanner := bufio.NewScanner(file)

	// Regex patterns to detect log levels
	levelPatterns := map[string]*regexp.Regexp{
		"ERROR":   regexp.MustCompile(`(?i)\b(error|err|fatal|panic)\b`),
		"WARNING": regexp.MustCompile(`(?i)\b(warn|warning)\b`),
		"INFO":    regexp.MustCompile(`(?i)\b(info)\b`),
		"DEBUG":   regexp.MustCompile(`(?i)\b(debug|trace)\b`),
	}

	// Timestamp regex patterns
	timestampPatterns := []*regexp.Regexp{
		regexp.MustCompile(`\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}`),
		regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`),
		regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`),
	}

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Detect log level
		level := "INFO" // default
		for lvl, pattern := range levelPatterns {
			if pattern.MatchString(line) {
				level = lvl
				break
			}
		}

		// Try to extract timestamp from the line
		timestamp := time.Now()
		for _, pattern := range timestampPatterns {
			if match := pattern.FindString(line); match != "" {
				// Try to parse the timestamp
				layouts := []string{
					"2006/01/02 15:04:05",
					"2006-01-02T15:04:05",
					"2006-01-02 15:04:05",
				}
				for _, layout := range layouts {
					if t, err := time.Parse(layout, match); err == nil {
						timestamp = t
						break
					}
				}
				break
			}
		}

		entry := models.LogEntry{
			Timestamp: timestamp,
			Level:     level,
			Message:   line,
			Source:    fmt.Sprintf("%s:line:%d", a.config.LogFilePath, lineNum),
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading log file: %w", err)
	}

	return entries, nil
}

// PushLogs sends collected logs to the ingestion service
func (a *Agent) PushLogs(entries []models.LogEntry) error {
	if len(entries) == 0 {
		log.Println("No logs to push")
		return nil
	}

	batch := models.LogBatch{
		TenantID: a.config.TenantID,
		AppName:  a.config.AppName,
		Logs:     entries,
	}

	jsonData, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("failed to marshal log batch: %w", err)
	}

	url := a.config.IngestionEndpoint + "/ingest"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ingestion service returned status %d: %s", resp.StatusCode, string(body))
	}

	var response models.IngestionResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if !response.Success {
		return fmt.Errorf("ingestion failed: %s", response.Message)
	}

	log.Printf("Successfully pushed %d logs to ingestion service", response.LogsReceived)
	return nil
}

// Run executes the agent's main workflow
func (a *Agent) Run() error {
	log.Printf("==============================================")
	log.Printf("  Log Collection Agent")
	log.Printf("==============================================")
	log.Printf("Tenant ID: %s", a.config.TenantID)
	log.Printf("App Name: %s", a.config.AppName)
	log.Printf("Log File: %s", a.config.LogFilePath)
	log.Printf("Ingestion Endpoint: %s", a.config.IngestionEndpoint)
	log.Printf("==============================================")

	// Check if log file exists
	if _, err := os.Stat(a.config.LogFilePath); os.IsNotExist(err) {
		return fmt.Errorf("log file does not exist: %s", a.config.LogFilePath)
	}

	// Collect logs
	log.Println("Collecting logs from file...")
	entries, err := a.CollectLogs()
	if err != nil {
		return fmt.Errorf("failed to collect logs: %w", err)
	}
	log.Printf("Collected %d log entries", len(entries))

	// Push logs
	log.Println("Pushing logs to ingestion service...")
	if err := a.PushLogs(entries); err != nil {
		return fmt.Errorf("failed to push logs: %w", err)
	}

	log.Println("Agent completed successfully")
	return nil
}

func main() {
	configPath := flag.String("config", "config.json", "Path to agent configuration file")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	config, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	agent := NewAgent(config)
	if err := agent.Run(); err != nil {
		log.Fatalf("Agent failed: %v", err)
	}
}
