package alerting

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ChannelKind identifies an outbound alerting integration.
type ChannelKind string

const (
	// KindWebhook delivers signed JSON payloads over HTTPS/HTTP.
	KindWebhook ChannelKind = "WEBHOOK"
	// KindSlack delivers formatted notifications to a Slack webhook.
	KindSlack ChannelKind = "SLACK"
	// KindPagerDuty delivers incident triggers to PagerDuty Events API.
	KindPagerDuty ChannelKind = "PAGERDUTY"
	// KindSMTP represents email alert delivery.
	KindSMTP ChannelKind = "SMTP"
)

// SignatureHeader is the HTTP header carrying the HMAC-SHA256 signature.
const SignatureHeader = "X-Scheduler-Signature-256"

// Event describes a workflow or job lifecycle alert.
type Event struct {
	WorkspaceID string    `json:"workspace_id"`
	WorkflowID  string    `json:"workflow_id"`
	JobID       string    `json:"job_id,omitempty"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

// Channel delivers alert events to an external destination.
type Channel interface {
	Kind() ChannelKind
	Send(ctx context.Context, event Event) error
}

// WebhookChannel posts signed JSON alerts to an HTTP endpoint.
type WebhookChannel struct {
	Endpoint string
	Secret   []byte
	Client   *http.Client
}

// Kind returns KindWebhook.
func (w *WebhookChannel) Kind() ChannelKind {
	return KindWebhook
}

// Send marshals event, signs it with HMAC-SHA256 when Secret is non-empty,
// and posts it to Endpoint.
func (w *WebhookChannel) Send(ctx context.Context, event Event) error {
	endpoint := strings.TrimSpace(w.Endpoint)
	parsed, err := url.ParseRequestURI(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("webhook endpoint must be a valid http or https URL")
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal alert event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, parsed.String(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if len(w.Secret) > 0 {
		req.Header.Set(SignatureHeader, SignPayload(body, w.Secret))
	}

	client := w.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	//nolint:gosec // Endpoint is an operator-configured webhook URL validated as http/https above.
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("deliver webhook alert: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}

// SignPayload returns the sha256=<hex> HMAC signature for payload.
func SignPayload(payload, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature checks an incoming SignatureHeader value in constant time.
func VerifySignature(payload, secret []byte, header string) bool {
	if len(secret) == 0 {
		return false
	}
	hexSig, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSig)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return hmac.Equal(got, mac.Sum(nil))
}

// Dispatcher fans out alert events to all registered channels.
type Dispatcher struct {
	channels []Channel
}

// NewDispatcher constructs a Dispatcher for channels.
func NewDispatcher(channels ...Channel) *Dispatcher {
	copied := make([]Channel, len(channels))
	copy(copied, channels)
	return &Dispatcher{channels: copied}
}

// Dispatch delivers event to every registered channel and joins any errors.
func (d *Dispatcher) Dispatch(ctx context.Context, event Event) error {
	if d == nil {
		return nil
	}
	var errs []error
	for _, ch := range d.channels {
		if ch == nil {
			continue
		}
		if err := ch.Send(ctx, event); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", ch.Kind(), err))
		}
	}
	return errors.Join(errs...)
}
