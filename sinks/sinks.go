package sinks

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	mrand "math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Sink defines the interface for log sinks.
type Sink interface {
	Write(ctx context.Context, data []byte) error
}

// StdoutSink writes to stdout.
type StdoutSink struct{}

func (s *StdoutSink) Write(ctx context.Context, data []byte) error {
	_, err := os.Stdout.Write(data)
	return err
}

// StderrSink writes to stderr.
type StderrSink struct{}

func (s *StderrSink) Write(ctx context.Context, data []byte) error {
	_, err := os.Stderr.Write(data)
	return err
}

// HTTPSink writes to an HTTP endpoint with a reusable client.
type HTTPSink struct {
	URL     string
	Headers map[string]string
	Client  *http.Client
}

func NewHTTPSink(url string, headers map[string]string) *HTTPSink {
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
		TLSHandshakeTimeout:   2 * time.Second,
		ResponseHeaderTimeout: 3 * time.Second,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       30 * time.Second,
	}
	return &HTTPSink{
		URL:     url,
		Headers: headers,
		Client: &http.Client{
			Timeout:   5 * time.Second,
			Transport: tr,
		},
	}
}

func (s *HTTPSink) Write(ctx context.Context, data []byte) error {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "POST", s.URL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("http: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range s.Headers {
		req.Header.Set(k, v)
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("http: do: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("http: %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// RetrySink wraps another sink with retry + jittered backoff.
type RetrySink struct {
	Sink       Sink
	MaxRetries int
	Backoff    time.Duration
}

func NewRetrySink(sink Sink, maxRetries int, backoff time.Duration) *RetrySink {
	return &RetrySink{Sink: sink, MaxRetries: maxRetries, Backoff: backoff}
}

func (s *RetrySink) Write(ctx context.Context, data []byte) error {
	var lastErr error
	// seed PRNG once for jitter
	var seed [8]byte
	_, _ = rand.Read(seed[:])
	rng := mrand.New(mrand.NewSource(int64(binary.LittleEndian.Uint64(seed[:]))))

	for attempt := 0; attempt <= s.MaxRetries; attempt++ {
		if err := s.Sink.Write(ctx, data); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if attempt == s.MaxRetries {
			break
		}
		// exponential backoff with ±25% jitter
		base := float64(s.Backoff) * math.Pow(2, float64(attempt))
		jitter := base * (0.75 + 0.5*rng.Float64())
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(jitter)):
		}
	}
	return fmt.Errorf("retry: failed after %d attempts: %w", s.MaxRetries+1, lastErr)
}

// Circuit breaker states.
type CircuitBreakerState int

const (
	StateClosed CircuitBreakerState = iota
	StateOpen
	StateHalfOpen
)

// CircuitBreakerSink wraps a sink with a simple circuit breaker.
type CircuitBreakerSink struct {
	Sink             Sink
	FailureThreshold int
	Timeout          time.Duration

	mu           sync.RWMutex
	state        CircuitBreakerState
	failures     int
	lastFailTime time.Time
	nextAttempt  time.Time
}

func NewCircuitBreakerSink(sink Sink, failureThreshold int, timeout time.Duration) *CircuitBreakerSink {
	return &CircuitBreakerSink{
		Sink:             sink,
		FailureThreshold: failureThreshold,
		Timeout:          timeout,
		state:            StateClosed,
	}
}

func (s *CircuitBreakerSink) Write(ctx context.Context, data []byte) error {
	// Fast path: read-only lock to check if we can try.
	s.mu.RLock()
	state := s.state
	next := s.nextAttempt
	s.mu.RUnlock()

	now := time.Now()
	if state == StateOpen && now.Before(next) {
		return fmt.Errorf("circuit: open until %v", next)
	}

	// For half-open probing, we need to mark the state. Upgrade to full lock.
	s.mu.Lock()
	// Re-check after lock.
	now = time.Now()
	switch s.state {
	case StateOpen:
		if now.Before(s.nextAttempt) {
			s.mu.Unlock()
			return fmt.Errorf("circuit: open until %v", s.nextAttempt)
		}
		s.state = StateHalfOpen
	case StateHalfOpen, StateClosed:
		// proceed
	}
	s.mu.Unlock()

	// Do the I/O outside locks.
	err := s.Sink.Write(ctx, data)

	// Update state based on result.
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.failures++
		s.lastFailTime = now
		if s.failures >= s.FailureThreshold {
			s.state = StateOpen
			if s.Timeout == 0 {
				s.nextAttempt = now.Add(5 * time.Second)
			} else {
				s.nextAttempt = now.Add(s.Timeout)
			}
		}
		return err
	}

	// Success path.
	if s.state == StateHalfOpen {
		s.state = StateClosed
	}
	s.failures = 0
	return nil
}

// SpoolSink persists frames to disk and drains on recovery.
// On-disk format: [u32 len][payload] repeated (big-endian).
type SpoolSink struct {
	Sink      Sink
	SpoolPath string

	mu sync.Mutex
}

func NewSpoolSink(sink Sink, spoolPath string) (*SpoolSink, error) {
	dir := filepath.Dir(spoolPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("spool: mkdir: %w", err)
	}
	return &SpoolSink{Sink: sink, SpoolPath: spoolPath}, nil
}

func (s *SpoolSink) Write(ctx context.Context, data []byte) error {
	// Try primary first.
	if err := s.Sink.Write(ctx, data); err == nil {
		// On success, attempt to drain any spooled data.
		s.drain(ctx)
		return nil
	}

	// Primary failed: append frame to spool.
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.SpoolPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("spool: open append: %w", err)
	}
	defer f.Close()
	if err := writeFrame(f, data); err != nil {
		return fmt.Errorf("spool: write frame: %w", err)
	}
	// Flush to disk.
	if err := f.Sync(); err != nil {
		return fmt.Errorf("spool: sync: %w", err)
	}
	return nil
}

func (s *SpoolSink) drain(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// If no file, nothing to do.
	src, err := os.Open(s.SpoolPath)
	if err != nil {
		return
	}
	defer src.Close()

	// Create a temp file to hold any remainder on failure.
	tmpPath := s.SpoolPath + ".tmp"
	tmp, err := os.Create(tmpPath)
	if err != nil {
		return
	}
	defer func() {
		tmp.Close()
		os.Remove(tmpPath) // cleaned unless we rename
	}()

	reader := bufio.NewReader(src)
	var pos int64
	for {
		frameStart := pos

		// Read length (4 bytes).
		lenBuf := make([]byte, 4)
		if _, err := io.ReadFull(reader, lenBuf); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				break
			}
			// Can't read; stop draining.
			return
		}
		pos += 4
		n := int(binary.BigEndian.Uint32(lenBuf))
		if n < 0 {
			return
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(reader, payload); err != nil {
			// Truncated; re-spool remainder including this frame header.
			_ = s.spliceRemainder(src, tmp, frameStart)
			_ = os.Rename(tmpPath, s.SpoolPath)
			return
		}
		pos += int64(n)

		// Try to send this frame.
		if err := s.Sink.Write(ctx, payload); err != nil {
			// Re-spool this frame and the remaining unread bytes.
			_ = s.spliceRemainder(src, tmp, frameStart)
			_ = os.Rename(tmpPath, s.SpoolPath)
			return
		}
	}

	// Drained everything: remove spool file.
	src.Close()
	_ = os.Remove(s.SpoolPath)
}

// spliceRemainder copies file bytes from offset to EOF into tmp as-is.
func (s *SpoolSink) spliceRemainder(src *os.File, tmp *os.File, off int64) error {
	if _, err := src.Seek(off, io.SeekStart); err != nil {
		return err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := io.Copy(tmp, src); err != nil {
		return err
	}
	return tmp.Sync()
}

func writeFrame(w io.Writer, payload []byte) error {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload)))
	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}
