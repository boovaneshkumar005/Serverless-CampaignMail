package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"

	campaign "campaign-mailer/cmd/campaign"
	"campaign-mailer/internal/db"
)

// main starts a plain HTTP server on :8080 that wraps the Lambda handler.
// Use this for fast local development — no Docker, no SAM, no AWS needed.
//
// Start with:
//
//	make local
//
// Then hit:
//
//	curl -X POST http://localhost:8080/campaign -d '{...}'
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Local server starting on http://localhost:%s", port)
	log.Println("MongoDB : " + getEnvOrDefault("MONGO_URI", "mongodb://localhost:27017"))
	log.Println("Sandbox : " + getEnvOrDefault("SENDGRID_SANDBOX", "true"))
	log.Println("Press Ctrl+C to stop")

	http.HandleFunc("/campaign", campaignHandler)
	http.HandleFunc("/health", healthHandler)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func campaignHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"message":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"message":"failed to read body"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Build a fake APIGatewayProxyRequest — same shape the real Lambda receives
	fakeReq := events.APIGatewayProxyRequest{
		HTTPMethod: r.Method,
		Path:       r.URL.Path,
		Body:       string(bodyBytes),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}

	// Call the REAL handler — exact same code as production Lambda
	resp, err := campaign.Handler(context.Background(), fakeReq)
	if err != nil {
		http.Error(w, `{"message":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write([]byte(resp.Body))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check database connectivity
	ctx := context.Background()
	dbErr := db.HealthCheck(ctx)

	response := map[string]interface{}{
		"status": "ok",
		"services": map[string]string{
			"database": "ok",
		},
	}

	if dbErr != nil {
		response["status"] = "degraded"
		response["services"].(map[string]string)["database"] = "error"
		response["error"] = dbErr.Error()
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(response)
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
