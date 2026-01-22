package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"
)

// Mock payment gateway that generates various log messages
// This simulates a DIFFERENT tenant's application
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

	fmt.Println("Payment Gateway Mock Server (Tenant: GlobalPay Inc)")
	fmt.Println("Generating sample logs...")

	// Simulate various payment operations
	simulateStartup()
	simulatePaymentProcessing()
	simulateRefundOperations()
	simulateFraudDetection()
	simulateReconciliation()
	simulateShutdown()

	fmt.Println("Log generation complete. Check app.log for output.")
	fmt.Println("Run the agent to push logs to the ingestion service.")
}

func simulateStartup() {
	log.Printf("INFO: Payment Gateway Service v3.2.0 initializing...")
	log.Printf("INFO: Loading PCI-DSS compliant configuration")
	log.Printf("INFO: Initializing HSM connection for encryption keys")
	log.Printf("INFO: HSM connection established (serial: HSM-2024-001)")
	log.Printf("INFO: Loading merchant configurations...")
	log.Printf("INFO: 156 merchant accounts loaded")
	log.Printf("INFO: Connecting to card networks: Visa, Mastercard, Amex, Discover")
	log.Printf("INFO: All card network connections established")
	log.Printf("INFO: Payment Gateway ready on port 443 (TLS 1.3)")
}

func simulatePaymentProcessing() {
	merchants := []string{"merchant_amazon", "merchant_walmart", "merchant_target", "merchant_bestbuy"}
	
	for i := 0; i < 15; i++ {
		txnID := fmt.Sprintf("TXN-%d-%d", time.Now().Unix(), rand.Intn(10000))
		merchant := merchants[rand.Intn(len(merchants))]
		amount := float64(rand.Intn(50000)+100) / 100

		log.Printf("INFO: Payment request received: %s (merchant: %s, amount: $%.2f)", txnID, merchant, amount)
		
		// Simulate processing steps
		log.Printf("DEBUG: Validating card details for %s", txnID)
		log.Printf("DEBUG: Running BIN lookup for card prefix 4532**", )
		
		// Random outcome
		outcome := rand.Float32()
		if outcome < 0.85 {
			log.Printf("INFO: Payment authorized: %s (auth_code: AUTH%d)", txnID, rand.Intn(1000000))
			log.Printf("INFO: Payment captured: %s", txnID)
		} else if outcome < 0.93 {
			log.Printf("WARNING: Payment declined: %s (reason: insufficient_funds)", txnID)
		} else if outcome < 0.97 {
			log.Printf("ERROR: Payment failed: %s (reason: card_expired)", txnID)
		} else {
			log.Printf("ERROR: Payment processing error: %s (reason: network_timeout)", txnID)
			log.Printf("INFO: Initiating automatic retry for %s", txnID)
		}
	}
}

func simulateRefundOperations() {
	log.Printf("INFO: Refund request received: REF-2024-001 (original TXN: TXN-12345)")
	log.Printf("INFO: Validating refund eligibility...")
	log.Printf("INFO: Refund approved: REF-2024-001 (amount: $49.99)")
	log.Printf("INFO: Refund processed successfully")

	log.Printf("INFO: Refund request received: REF-2024-002 (original TXN: TXN-67890)")
	log.Printf("WARNING: Partial refund requested (original: $199.99, refund: $50.00)")
	log.Printf("INFO: Partial refund processed: REF-2024-002")

	log.Printf("INFO: Refund request received: REF-2024-003 (original TXN: TXN-99999)")
	log.Printf("ERROR: Refund rejected: REF-2024-003 (reason: transaction_not_found)")
}

func simulateFraudDetection() {
	log.Printf("INFO: Fraud detection engine analyzing transactions...")
	
	log.Printf("WARNING: FRAUD_ALERT: Suspicious velocity detected for card ending 4532")
	log.Printf("INFO: 5 transactions in 2 minutes from different merchants")
	log.Printf("INFO: Card 4532 flagged for review")

	log.Printf("ERROR: FRAUD_ALERT: High-risk transaction blocked: TXN-FRAUD-001")
	log.Printf("INFO: Transaction details: $9,999.00 to high-risk merchant category")
	log.Printf("INFO: Cardholder notification sent")

	log.Printf("WARNING: FRAUD_ALERT: Geographic anomaly detected")
	log.Printf("INFO: Card used in US and UK within 30 minutes")
	log.Printf("INFO: Transaction held for 3D Secure verification")

	log.Printf("INFO: Fraud analysis complete: 3 alerts generated, 1 transaction blocked")
}

func simulateReconciliation() {
	log.Printf("INFO: Starting end-of-day reconciliation process")
	log.Printf("INFO: Processing transactions for settlement...")
	
	log.Printf("INFO: Settlement batch BATCH-2024-001 created")
	log.Printf("INFO: Batch contains 1,234 transactions totaling $98,765.43")
	
	log.Printf("INFO: Submitting batch to acquiring bank...")
	log.Printf("INFO: Settlement batch accepted by acquirer")

	log.Printf("WARNING: Reconciliation discrepancy found:")
	log.Printf("WARNING: Expected: $98,765.43, Received confirmation: $98,755.43")
	log.Printf("INFO: Discrepancy logged for investigation (case: DISC-2024-001)")

	log.Printf("INFO: Reconciliation completed at %s", time.Now().Format(time.RFC3339))
}

func simulateShutdown() {
	log.Printf("INFO: Shutdown signal received")
	log.Printf("INFO: Completing in-flight transactions...")
	log.Printf("INFO: 3 pending transactions completed")
	log.Printf("INFO: Closing HSM connection")
	log.Printf("INFO: Disconnecting from card networks")
	log.Printf("INFO: Payment Gateway shutdown complete")
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
