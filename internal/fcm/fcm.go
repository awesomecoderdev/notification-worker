package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"notification-worker/config"
	"notification-worker/internal/dto"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Notification struct {
	cfg *config.Config

	token       string
	expiry      time.Time
	tokenSource oauth2.TokenSource

	mu   sync.Mutex
	http *http.Client
}

func NewNotification(cfg *config.Config) (*Notification, error) {
	ctx := context.Background()

	creds, err := google.FindDefaultCredentials(
		ctx,
		"https://www.googleapis.com/auth/firebase.messaging",
	)

	if err != nil {
		return nil, err
	}

	return &Notification{
		cfg:         cfg,
		tokenSource: creds.TokenSource,
		http: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        2000,
				MaxIdleConnsPerHost: 2000,
				MaxConnsPerHost:     2000,
				IdleConnTimeout:     90 * time.Second,
				ForceAttemptHTTP2:   true,
			},
		},
	}, nil
}

func (n *Notification) Send(ctx context.Context, p *dto.Payload) error {
	payload := map[string]any{
		"message": map[string]any{
			"token":        p.Token,
			"notification": p.Notification,
			"data":         p.Data,
			"android": map[string]string{
				"priority": "HIGH",
			},
			"apns": map[string]any{
				"payload": map[string]any{
					"aps": map[string]string{
						"sound": "default",
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)

	token, err := n.accessToken()
	if err != nil {
		return fmt.Errorf("⚠️ Access Token error: %s", err.Error())
	}

	url := fmt.Sprintf(
		"https://fcm.googleapis.com/v1/projects/%s/messages:send",
		n.cfg.PROJECT_ID,
	)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.http.Do(req)
	if err != nil {
		return fmt.Errorf("⚠️ Http error: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("⚠️ Fcm RATE_LIMIT exceeded: %d", resp.StatusCode)
	}

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("⚠️ Fcm error %d: %s", resp.StatusCode, string(body))
	}

	// response, _ := io.ReadAll(resp.Body)
	// log.Printf("✅ Fcm response %d: %s", resp.StatusCode, string(response))

	return nil
}

func (n *Notification) accessToken() (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.token != "" && time.Now().Before(n.expiry) {
		return n.token, nil
	}

	tok, err := n.tokenSource.Token()
	if err != nil {
		return "", err
	}

	n.token = tok.AccessToken
	n.expiry = tok.Expiry.Add(-5 * time.Minute)

	return n.token, nil
}
