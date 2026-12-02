package scaleway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// serveTooManyRequests answers 429 to the first `rejections` requests, then 200.
func serveTooManyRequests(t *testing.T, rejections int32, retryAfter string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) <= rejections {
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func fastTransport() *rateLimitRetryTransport {
	transport := newRateLimitRetryTransport(http.DefaultTransport)
	transport.baseDelay = time.Millisecond
	transport.maxDelay = 5 * time.Millisecond
	return transport
}

func TestRateLimitRetryTransportRetriesUntilSuccess(t *testing.T) {
	server, calls := serveTooManyRequests(t, 3, "")
	client := &http.Client{Transport: fastTransport()}

	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK || calls.Load() != 4 {
		t.Fatalf("got status %d after %d calls, want 200 after 4", resp.StatusCode, calls.Load())
	}
}

func TestRateLimitRetryTransportGivesUpAfterMaxRetries(t *testing.T) {
	server, calls := serveTooManyRequests(t, 100, "")
	transport := fastTransport()
	client := &http.Client{Transport: transport}

	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	// The last 429 reaches the caller, which reports it as before
	want := int32(transport.maxRetries + 1)
	if resp.StatusCode != http.StatusTooManyRequests || calls.Load() != want {
		t.Fatalf("got status %d after %d calls, want 429 after %d", resp.StatusCode, calls.Load(), want)
	}
}

func TestRateLimitRetryTransportDoesNotReplayWrites(t *testing.T) {
	server, calls := serveTooManyRequests(t, 1, "")
	client := &http.Client{Transport: fastTransport()}

	resp, err := client.Post(server.URL, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusTooManyRequests || calls.Load() != 1 {
		t.Fatalf("got status %d after %d calls, want 429 after 1", resp.StatusCode, calls.Load())
	}
}

func TestRateLimitRetryTransportFailsFastOnALongRetryAfter(t *testing.T) {
	server, calls := serveTooManyRequests(t, 100, "3600")
	client := &http.Client{Transport: fastTransport()}

	start := time.Now()
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Waiting a fraction of the hour asked for would only be throttled again
	if resp.StatusCode != http.StatusTooManyRequests || calls.Load() != 1 {
		t.Fatalf("got status %d after %d calls, want 429 after 1", resp.StatusCode, calls.Load())
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("waited %s, want the 429 returned at once", elapsed)
	}
}

func TestRateLimitRetryTransportStopsWhenTheContextEnds(t *testing.T) {
	server, _ := serveTooManyRequests(t, 100, "")
	transport := newRateLimitRetryTransport(http.DefaultTransport)
	client := &http.Client{Transport: transport}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)

	start := time.Now()
	if resp, err := client.Do(req); err == nil {
		_ = resp.Body.Close()
		t.Fatal("want an error once the context is done")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("waited %s, want the retry to stop with the context", elapsed)
	}
}

func TestRateLimitRetryTransportDelay(t *testing.T) {
	transport := newRateLimitRetryTransport(http.DefaultTransport)

	if got, ok := transport.delay(0, "3"); got != 3*time.Second || !ok {
		t.Errorf("Retry-After 3: got %s, %t, want 3s, true", got, ok)
	}
	if _, ok := transport.delay(0, "3600"); ok {
		t.Errorf("Retry-After 3600: got true, want false past the %s cap", transport.maxDelay)
	}
	for attempt, upper := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 10 * time.Second, 10 * time.Second} {
		if got, ok := transport.delay(attempt, ""); got < upper/2 || got > upper || !ok {
			t.Errorf("attempt %d: got %s, %t, want between %s and %s, true", attempt, got, ok, upper/2, upper)
		}
	}
}
