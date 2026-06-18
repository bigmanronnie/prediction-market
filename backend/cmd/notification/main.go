package main

import (
	"log"
	"net/http"
	"os"

	"github.com/bashiri/prediction-market/pkg/middleware"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/notifications/sms", handleSendSMS)
	mux.HandleFunc("POST /api/v1/notifications/email", handleSendEmail)
	mux.HandleFunc("POST /api/v1/notifications/push", handleSendPush)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	handler := middleware.CORS(middleware.Logger(mux))
	log.Printf("notification-service listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func handleSendSMS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"sent","provider":"africas_talking"}`))
}

func handleSendEmail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"sent","provider":"sendgrid"}`))
}

func handleSendPush(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"sent","provider":"firebase"}`))
}
