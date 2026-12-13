package alerting_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hitesh22rana/chronoverse/internal/pkg/alerting"
)

func TestWebhookChannelAndDispatcher(t *testing.T) {
	t.Parallel()

	secret := []byte("super-secret-webhook-key")
	var receivedBody []byte
	var receivedSig string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		receivedBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("ReadAll: %v", err)
		}
		receivedSig = r.Header.Get(alerting.SignatureHeader)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	dispatcher := alerting.NewDispatcher(&alerting.WebhookChannel{
		Endpoint: srv.URL,
		Secret:   secret,
		Client:   srv.Client(),
	})

	event := alerting.Event{
		WorkspaceID: "ws-1",
		WorkflowID:  "wf-1",
		JobID:       "job-1",
		Status:      "FAILED",
		Reason:      "container exited with status 1",
		OccurredAt:  time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
	}

	if err := dispatcher.Dispatch(context.Background(), event); err != nil {
		t.Fatalf("Dispatch() err = %v", err)
	}

	if !alerting.VerifySignature(receivedBody, secret, receivedSig) {
		t.Fatalf("VerifySignature() = false for sig %q", receivedSig)
	}
	if alerting.VerifySignature(receivedBody, []byte("wrong"), receivedSig) {
		t.Fatal("VerifySignature() unexpectedly succeeded with wrong secret")
	}
}
