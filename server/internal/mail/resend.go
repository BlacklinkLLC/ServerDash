package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	resendURL      = "https://api.resend.com/emails"
	resendAttempts = 3
	// Longer waits are left to the caller, which can retry later.
	resendMaxWait = 10 * time.Second
)

// Resend sends through resend.com's HTTP API.
type Resend struct {
	Key string

	url   string                                     // tests
	sleep func(context.Context, time.Duration) error // tests
}

func (r *Resend) Send(ctx context.Context, m Message) error {
	body, err := json.Marshal(map[string]any{"from": m.From, "to": m.To, "subject": oneLine(m.Subject), "text": m.Text})
	if err != nil {
		return err
	}
	sleep := r.sleep
	if sleep == nil {
		sleep = wait
	}
	backoff := time.Second
	for attempt := 1; ; attempt++ {
		retry, after, err := r.post(ctx, m.ID, body)
		if err == nil {
			return nil
		}
		if !retry {
			return err
		}
		pause := max(after, backoff)
		if attempt == resendAttempts || pause > resendMaxWait {
			return &Error{Err: err, RetryAfter: after}
		}
		if serr := sleep(ctx, pause); serr != nil {
			return &Error{Err: err, RetryAfter: after}
		}
		backoff *= 2
	}
}

// post makes one attempt. Every attempt carries the same Idempotency-Key,
// so one that got through before its reply was lost isn't sent twice.
func (r *Resend) post(ctx context.Context, id string, body []byte) (retry bool, after time.Duration, err error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	url := r.url
	if url == "" {
		url = resendURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return false, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+r.Key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ServerDash")
	if id != "" {
		req.Header.Set("Idempotency-Key", id)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return true, 0, fmt.Errorf("couldn't reach Resend: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	if resp.StatusCode < 300 {
		return false, 0, nil
	}
	var e struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &e)
	if e.Message == "" {
		e.Message = resp.Status
	}
	err = errors.New(redact(fmt.Sprintf("Resend: %s (%d)", oneLine(e.Message), resp.StatusCode), r.Key))
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return true, retryAfter(resp.Header.Get("Retry-After")), err
	case resp.StatusCode == http.StatusConflict && e.Name == "concurrent_idempotent_requests":
		return true, 0, err // an earlier attempt is still being processed
	}
	return resp.StatusCode >= 500, 0, err
}

func retryAfter(v string) time.Duration {
	if n, err := strconv.ParseFloat(v, 64); err == nil && n > 0 && n < 86400 {
		return time.Duration(n * float64(time.Second))
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(0, time.Until(t))
	}
	return 0
}

func wait(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
