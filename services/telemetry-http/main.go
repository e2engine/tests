package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	defaultAddress = "127.0.0.1:39091"

	installationID    = "AAAAAAAAAAAAAAAAAAAAAA"
	installationToken = "et_AAAAAAAAAAAAAAAAAAAAAA.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

	maxRequestBodyBytes = 64 * 1024
)

type options struct {
	address             string
	recordsPath         string
	registrationStatus  int
	registrationBody    string
	eventsStatus        int
	expectedBearerToken string
	shutdownTimeout     time.Duration
}

type requestRecord struct {
	ReceivedAt    time.Time       `json:"received_at"`
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	ContentType   string          `json:"content_type,omitempty"`
	Authorization string          `json:"authorization,omitempty"`
	Body          json.RawMessage `json:"body,omitempty"`
}

type recorder struct {
	mu   sync.Mutex
	file *os.File
}

func newRecorder(path string) (*recorder, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("records path is required")
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open records file: %w", err)
	}

	return &recorder{file: file}, nil
}

func (r *recorder) record(request *http.Request, body []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	record := requestRecord{
		ReceivedAt:    time.Now().UTC(),
		Method:        request.Method,
		Path:          request.URL.Path,
		ContentType:   request.Header.Get("Content-Type"),
		Authorization: request.Header.Get("Authorization"),
	}
	if len(body) > 0 {
		record.Body = append(json.RawMessage(nil), body...)
	}

	if err := json.NewEncoder(r.file).Encode(record); err != nil {
		return fmt.Errorf("write request record: %w", err)
	}
	if err := r.file.Sync(); err != nil {
		return fmt.Errorf("sync request record: %w", err)
	}
	return nil
}

func (r *recorder) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.file.Close()
}

type server struct {
	options  options
	recorder *recorder
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /v1/installations", s.createInstallation)
	mux.HandleFunc("POST /v1/events", s.createEvents)
	return mux
}

func (s *server) health(writer http.ResponseWriter, _ *http.Request) {
	writer.WriteHeader(http.StatusOK)
}

func (s *server) createInstallation(writer http.ResponseWriter, request *http.Request) {
	body, ok := s.readBody(writer, request)
	if !ok {
		return
	}
	if err := s.recorder.record(request, body); err != nil {
		http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if s.options.registrationStatus != http.StatusCreated {
		writer.WriteHeader(s.options.registrationStatus)
		return
	}

	bodyValue := s.options.registrationBody
	if bodyValue == "" {
		bodyValue = `{"id":"` + installationID + `","token":"` + installationToken + `"}`
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(writer, bodyValue)
}

func (s *server) createEvents(writer http.ResponseWriter, request *http.Request) {
	body, ok := s.readBody(writer, request)
	if !ok {
		return
	}
	if err := s.recorder.record(request, body); err != nil {
		http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if request.Header.Get("Authorization") != "Bearer "+s.options.expectedBearerToken {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}
	if !validEventsBody(body) {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	writer.WriteHeader(s.options.eventsStatus)
}

func (s *server) readBody(writer http.ResponseWriter, request *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(request.Body, maxRequestBodyBytes+1))
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return nil, false
	}
	if len(body) > maxRequestBodyBytes {
		writer.WriteHeader(http.StatusRequestEntityTooLarge)
		return nil, false
	}
	return body, true
}

func validEventsBody(body []byte) bool {
	var value struct {
		Events []json.RawMessage `json:"events"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return false
	}
	return len(value.Events) > 0 && len(value.Events) <= 25
}

func parseOptions() options {
	var value options
	flag.StringVar(&value.address, "address", defaultAddress, "HTTP listen address")
	flag.StringVar(&value.recordsPath, "records", "", "JSONL request records path")
	flag.IntVar(&value.registrationStatus, "registration-status", http.StatusCreated, "registration response status")
	flag.StringVar(&value.registrationBody, "registration-body", "", "registration response body override")
	flag.IntVar(&value.eventsStatus, "events-status", http.StatusNoContent, "events response status")
	flag.StringVar(&value.expectedBearerToken, "expected-token", installationToken, "expected bearer token")
	flag.DurationVar(&value.shutdownTimeout, "shutdown-timeout", 2*time.Second, "graceful shutdown timeout")
	flag.Parse()
	return value
}

func run() error {
	value := parseOptions()
	records, err := newRecorder(value.recordsPath)
	if err != nil {
		return err
	}
	defer func() { _ = records.close() }()

	handler := (&server{options: value, recorder: records}).routes()
	httpServer := &http.Server{
		Addr:              value.address,
		Handler:           handler,
		ReadHeaderTimeout: 2 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), value.shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
