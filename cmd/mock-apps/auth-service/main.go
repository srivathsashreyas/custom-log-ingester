package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"
)

// Mock authentication service that generates various log messages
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

	fmt.Println("Authentication Service Mock Server")
	fmt.Println("Generating sample logs...")

	// Simulate various authentication operations
	simulateStartup()
	simulateAuthenticationRequests()
	simulateTokenOperations()
	simulateSecurityEvents()
	simulateMFAOperations()
	simulateSessionManagement()
	simulateShutdown()

	fmt.Println("Log generation complete. Check app.log for output.")
	fmt.Println("Run the agent to push logs to the ingestion service.")
}

func simulateStartup() {
	log.Printf("INFO: Authentication Service v2.5.1 starting...")
	log.Printf("INFO: Loading RSA keys from /etc/auth/keys/")
	log.Printf("INFO: JWT signing key loaded successfully")
	log.Printf("INFO: Connecting to user database...")
	log.Printf("INFO: Database connection pool established (min=5, max=20)")
	log.Printf("INFO: Loading OAuth2 provider configurations")
	log.Printf("INFO: Configured providers: Google, GitHub, Microsoft")
	log.Printf("INFO: Rate limiter initialized (100 req/min per IP)")
	log.Printf("INFO: Service ready on port 8081")
}

func simulateAuthenticationRequests() {
	// Successful authentications
	log.Printf("INFO: Authentication request from IP 10.0.0.15")
	log.Printf("INFO: User john.doe@example.com authenticated via password")
	log.Printf("INFO: Session created for user john.doe@example.com (session_id: sess_abc123)")

	log.Printf("INFO: Authentication request from IP 10.0.0.22")
	log.Printf("INFO: User jane.smith@example.com authenticated via OAuth2 (provider: Google)")
	log.Printf("INFO: Session created for user jane.smith@example.com (session_id: sess_def456)")

	// Failed authentications
	log.Printf("WARNING: Failed authentication attempt for user unknown@example.com")
	log.Printf("WARNING: Invalid password attempt for user admin@example.com from IP 192.168.1.50")
	log.Printf("WARNING: Failed authentication attempt for user admin@example.com (attempt 2/5)")
	log.Printf("WARNING: Failed authentication attempt for user admin@example.com (attempt 3/5)")
	log.Printf("ERROR: Account admin@example.com temporarily locked due to multiple failed attempts")

	// Suspicious activity
	log.Printf("ERROR: SECURITY: Brute force attack detected from IP 45.33.32.156")
	log.Printf("INFO: IP 45.33.32.156 added to blocklist for 24 hours")
}

func simulateTokenOperations() {
	log.Printf("INFO: Generating access token for user john.doe@example.com")
	log.Printf("DEBUG: Token claims: {sub: user_123, exp: 1706745600, iss: auth-service}")
	log.Printf("INFO: Access token generated (expires in 3600 seconds)")

	log.Printf("INFO: Refresh token request from session sess_abc123")
	log.Printf("INFO: Token refreshed successfully for user john.doe@example.com")

	log.Printf("INFO: Token validation request for API gateway")
	log.Printf("DEBUG: Validating token signature...")
	log.Printf("INFO: Token validated successfully")

	log.Printf("WARNING: Expired token presented by user old_user@example.com")
	log.Printf("INFO: Prompting user old_user@example.com to re-authenticate")

	log.Printf("ERROR: Invalid token signature detected - possible tampering")
	log.Printf("ERROR: SECURITY: Token forgery attempt logged for investigation")
}

func simulateSecurityEvents() {
	log.Printf("INFO: Running security audit job")
	log.Printf("INFO: Checking for compromised credentials...")
	log.Printf("WARNING: User bob@example.com password found in breach database")
	log.Printf("INFO: Password reset required flag set for bob@example.com")

	log.Printf("INFO: Analyzing login patterns...")
	log.Printf("WARNING: Unusual login location for user alice@example.com (Country: RU)")
	log.Printf("INFO: Verification email sent to alice@example.com")

	log.Printf("ERROR: SECURITY: Multiple accounts accessed from same IP in short timeframe")
	log.Printf("INFO: Flagging accounts for review: user_234, user_567, user_890")
}

func simulateMFAOperations() {
	log.Printf("INFO: MFA challenge initiated for user secure_user@example.com")
	log.Printf("INFO: Sending TOTP code via SMS to +1***456")
	log.Printf("INFO: MFA code verified successfully")
	log.Printf("INFO: User secure_user@example.com fully authenticated with MFA")

	log.Printf("INFO: MFA challenge initiated for user another_user@example.com")
	log.Printf("WARNING: Invalid MFA code entered (attempt 1/3)")
	log.Printf("WARNING: Invalid MFA code entered (attempt 2/3)")
	log.Printf("INFO: MFA code verified on attempt 3")

	log.Printf("INFO: User new_user@example.com enrolling in MFA")
	log.Printf("INFO: TOTP secret generated for new_user@example.com")
	log.Printf("INFO: MFA enrollment completed successfully")
}

func simulateSessionManagement() {
	log.Printf("INFO: Active sessions cleanup job started")
	log.Printf("INFO: Found 1,247 active sessions")
	log.Printf("INFO: Expired 89 stale sessions (idle > 24h)")
	log.Printf("INFO: Session cleanup completed")

	log.Printf("INFO: User john.doe@example.com requested logout")
	log.Printf("INFO: Session sess_abc123 invalidated")
	log.Printf("INFO: Logout successful for john.doe@example.com")

	log.Printf("INFO: Admin requested force-logout for user suspicious@example.com")
	log.Printf("INFO: All 3 sessions terminated for suspicious@example.com")
}

func simulateShutdown() {
	log.Printf("INFO: Graceful shutdown initiated")
	log.Printf("INFO: Stopping new authentication requests")
	log.Printf("INFO: Waiting for 5 pending requests to complete...")
	log.Printf("INFO: All pending requests completed")
	log.Printf("INFO: Closing database connections")
	log.Printf("INFO: Authentication Service shutdown complete")
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
