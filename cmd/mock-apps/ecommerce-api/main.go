package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"
)

// Mock e-commerce API that generates various log messages
func main() {
	// Set up logging to write to a file
	logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Printf("Error: Failed to create log file: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()

	// Configure standard logger to write to file
	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime)

	fmt.Println("E-Commerce API Mock Server")
	fmt.Println("Generating sample logs...")

	// Simulate various API operations
	simulateStartup()
	simulateUserOperations()
	simulateOrderProcessing()
	simulatePaymentOperations()
	simulateInventoryOperations()
	simulateShutdown()

	fmt.Println("Log generation complete. Check app.log for output.")
	fmt.Println("Run the agent to push logs to the ingestion service.")
}

func simulateStartup() {
	log.Printf("INFO: E-Commerce API Server starting up...")
	log.Printf("INFO: Loading configuration from environment")
	log.Printf("INFO: Connecting to database server at db.internal:5432")
	log.Printf("INFO: Database connection established successfully")
	log.Printf("INFO: Initializing Redis cache connection")
	log.Printf("INFO: Cache connection established")
	log.Printf("INFO: Loading product catalog (15,432 items)")
	log.Printf("INFO: Server ready, listening on port 8080")
}

func simulateUserOperations() {
	users := []string{"user_123", "user_456", "user_789", "user_101", "user_202"}
	actions := []string{"login", "browse", "add_to_cart", "checkout", "logout"}

	for i := 0; i < 10; i++ {
		user := users[rand.Intn(len(users))]
		action := actions[rand.Intn(len(actions))]

		switch action {
		case "login":
			log.Printf("INFO: User %s authenticated successfully", user)
		case "browse":
			log.Printf("DEBUG: User %s browsing category: Electronics", user)
		case "add_to_cart":
			productID := rand.Intn(10000) + 1000
			log.Printf("INFO: User %s added product_%d to cart", user, productID)
		case "checkout":
			log.Printf("INFO: User %s initiated checkout process", user)
		case "logout":
			log.Printf("INFO: User %s session terminated", user)
		}
	}

	// Simulate some failed operations
	log.Printf("WARNING: User user_999 failed login attempt (invalid credentials)")
	log.Printf("WARNING: Rate limit approaching for IP 192.168.1.100")
}

func simulateOrderProcessing() {
	log.Printf("INFO: Processing order ORD-2024-001 for user_123")
	log.Printf("INFO: Validating order items...")
	log.Printf("INFO: Order ORD-2024-001 validated successfully")
	log.Printf("INFO: Calculating shipping costs for zone US-WEST")
	log.Printf("INFO: Shipping cost calculated: $12.99")

	log.Printf("INFO: Processing order ORD-2024-002 for user_456")
	log.Printf("ERROR: Order ORD-2024-002 validation failed: Item SKU-9999 out of stock")
	log.Printf("INFO: Notifying user_456 about stock issue")

	log.Printf("INFO: Processing order ORD-2024-003 for user_789")
	log.Printf("INFO: Order ORD-2024-003 completed successfully")
	log.Printf("INFO: Sending confirmation email to user_789")
}

func simulatePaymentOperations() {
	log.Printf("INFO: Initiating payment for order ORD-2024-001")
	log.Printf("INFO: Connecting to payment gateway: stripe")
	log.Printf("INFO: Payment authorization successful for $299.99")
	log.Printf("INFO: Payment captured for order ORD-2024-001")

	log.Printf("INFO: Initiating payment for order ORD-2024-004")
	log.Printf("ERROR: Payment declined for order ORD-2024-004: Insufficient funds")
	log.Printf("WARNING: Retry payment attempt 1 for order ORD-2024-004")
	log.Printf("ERROR: Payment retry failed for order ORD-2024-004")
	log.Printf("INFO: Order ORD-2024-004 marked as payment_failed")
}

func simulateInventoryOperations() {
	log.Printf("INFO: Running inventory sync job")
	log.Printf("INFO: Syncing with warehouse WH-001...")
	log.Printf("INFO: Updated inventory for 234 products")
	log.Printf("WARNING: Low stock alert: Product SKU-1234 has only 5 units remaining")
	log.Printf("WARNING: Low stock alert: Product SKU-5678 has only 2 units remaining")
	log.Printf("INFO: Inventory sync completed in 2.3 seconds")
}

func simulateShutdown() {
	log.Printf("INFO: Received shutdown signal")
	log.Printf("INFO: Draining active connections...")
	log.Printf("INFO: Closing database connections")
	log.Printf("INFO: Flushing cache to disk")
	log.Printf("INFO: Server shutdown complete")
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
