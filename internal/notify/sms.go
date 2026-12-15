package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"virelia/internal/platform/httpx"
)

type Termii struct {
	APIKey   string
	SenderID string
	BaseURL  string
}

func (t Termii) SendSMS(ctx context.Context, to, message string) error {
	if t.APIKey == "" {
		log.Printf("SMS to %s: %s", to, message)
		return nil
	}

	body, err := json.Marshal(map[string]string{
		"api_key": t.APIKey,
		"to":      strings.TrimPrefix(to, "+"),
		"from":    t.SenderID,
		"sms":     message,
		"type":    "plain",
		"channel": "generic",
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST",
		t.BaseURL+"/api/sms/send", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		return fmt.Errorf("%w: termii returned %d", httpx.ErrSMSFailed, res.StatusCode)
	}

	return nil
}
