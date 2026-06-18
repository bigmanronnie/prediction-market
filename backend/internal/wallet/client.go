package wallet

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

type HoldResponse struct {
	HoldID         string `json:"hold_id"`
	AmountCents    int64  `json:"amount_cents"`
	AvailableCents int64  `json:"available_cents"`
}

type SettleRequest struct {
	FromUserID  string `json:"from_user_id"`
	ToUserID    string `json:"to_user_id"`
	AmountCents int64  `json:"amount_cents"`
	Reference   string `json:"reference"`
}

type BalanceResponse struct {
	UserID         string `json:"user_id"`
	AvailableCents int64  `json:"available_cents"`
	HeldCents      int64  `json:"held_cents"`
	TotalCents     int64  `json:"total_cents"`
}

func (c *Client) GetBalance(userID uuid.UUID) (*BalanceResponse, error) {
	resp, err := c.http.Get(fmt.Sprintf("%s/api/v1/wallet/%s/balance", c.baseURL, userID))
	if err != nil {
		return nil, fmt.Errorf("wallet request failed: %w", err)
	}
	defer resp.Body.Close()

	var bal BalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&bal); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	return &bal, nil
}

func (c *Client) PlaceHold(userID, marketID uuid.UUID, amountCents int64) (*HoldResponse, error) {
	body := map[string]interface{}{
		"market_id":    marketID.String(),
		"amount_cents": amountCents,
	}
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	resp, err := c.http.Post(
		fmt.Sprintf("%s/api/v1/wallet/%s/hold", c.baseURL, userID),
		"application/json",
		&buf,
	)
	if err != nil {
		return nil, fmt.Errorf("hold request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&errBody)
		return nil, fmt.Errorf("hold rejected: %s", errBody.Error)
	}

	var hr HoldResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	return &hr, nil
}

func (c *Client) ReleaseHold(userID, holdID uuid.UUID) error {
	req, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("%s/api/v1/wallet/%s/release/%s", c.baseURL, userID, holdID),
		nil,
	)
	if err != nil {
		return err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("release request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&errBody)
		return fmt.Errorf("release rejected: %s", errBody.Error)
	}
	return nil
}

func (c *Client) Settle(fromUserID, toUserID uuid.UUID, amountCents int64, ref string) error {
	body := SettleRequest{
		FromUserID:  fromUserID.String(),
		ToUserID:    toUserID.String(),
		AmountCents: amountCents,
		Reference:   ref,
	}
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	resp, err := c.http.Post(
		fmt.Sprintf("%s/api/v1/wallet/%s/settle", c.baseURL, fromUserID),
		"application/json",
		&buf,
	)
	if err != nil {
		return fmt.Errorf("settle request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&errBody)
		return fmt.Errorf("settle rejected: %s", errBody.Error)
	}
	return nil
}

func (c *Client) Deposit(userID uuid.UUID, amountCents int64) error {
	body := map[string]interface{}{
		"amount_cents": amountCents,
	}
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	resp, err := c.http.Post(
		fmt.Sprintf("%s/api/v1/wallet/%s/deposit", c.baseURL, userID),
		"application/json",
		&buf,
	)
	if err != nil {
		return fmt.Errorf("deposit request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&errBody)
		return fmt.Errorf("deposit rejected: %s", errBody.Error)
	}
	return nil
}
