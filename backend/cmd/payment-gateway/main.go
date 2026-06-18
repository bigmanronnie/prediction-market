package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/bashiri/prediction-market/pkg/middleware"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/payments/mpesa/stkpush", handleSTKPush)
	mux.HandleFunc("POST /api/v1/payments/mpesa/callback", handleMpesaCallback)
	mux.HandleFunc("POST /api/v1/payments/stripe/create", handleStripeCreate)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	handler := middleware.CORS(middleware.Logger(mux))
	log.Printf("payment-gateway listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

type STKPushRequest struct {
	Phone       string `json:"phone"`
	Amount      int    `json:"amount"`
	Reference   string `json:"reference"`
}

type STKPushResponse struct {
	Success       bool   `json:"success"`
	CheckoutID    string `json:"checkout_request_id"`
	ResponseCode  string `json:"response_code"`
	ResponseDesc  string `json:"response_description"`
}

func handleSTKPush(w http.ResponseWriter, r *http.Request) {
	var req STKPushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	log.Printf("STK push to %s: KES %d", req.Phone, req.Amount)

	resp := STKPushResponse{
		Success:      true,
		CheckoutID:   "ws_CO_" + req.Reference + "_" + req.Phone,
		ResponseCode: "0",
		ResponseDesc: "Success. Request accepted for processing",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type MpesaCallback struct {
	Body struct {
		StkCallback struct {
			MerchantRequestID string `json:"MerchantRequestID"`
			CheckoutRequestID string `json:"CheckoutRequestID"`
			ResultCode        int    `json:"ResultCode"`
			ResultDesc        string `json:"ResultDesc"`
			CallbackMetadata  *struct {
				Item []struct {
					Name  string      `json:"Name"`
					Value interface{} `json:"Value,omitempty"`
				} `json:"Item"`
			} `json:"CallbackMetadata,omitempty"`
		} `json:"stkCallback"`
	} `json:"Body"`
}

func handleMpesaCallback(w http.ResponseWriter, r *http.Request) {
	var cb MpesaCallback
	if err := json.NewDecoder(r.Body).Decode(&cb); err != nil {
		http.Error(w, `{"error":"invalid callback"}`, http.StatusBadRequest)
		return
	}

	result := cb.Body.StkCallback
	if result.ResultCode == 0 {
		log.Printf("M-Pesa payment successful: %s", result.CheckoutRequestID)
	} else {
		log.Printf("M-Pesa payment failed: %s - %s", result.CheckoutRequestID, result.ResultDesc)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type StripeRequest struct {
	Amount      int    `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
}

func handleStripeCreate(w http.ResponseWriter, r *http.Request) {
	var req StripeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"client_secret": "pi_mock_" + req.Description,
		"amount":        req.Amount,
		"currency":      req.Currency,
	})
}
