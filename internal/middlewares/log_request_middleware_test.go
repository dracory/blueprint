package middlewares

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"project/internal/testutils"
	"strings"
	"testing"

	"github.com/dracory/test"
)

func TestLogRequestMiddleware(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/test-path", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if !strings.Contains(logOutput, "GET request") {
		t.Errorf("Expected log to contain 'request', got %s", logOutput)
	}
	if !strings.Contains(logOutput, "test-path") {
		t.Errorf("Expected log to contain 'test-path', got %s", logOutput)
	}
	if !strings.Contains(logOutput, "GET") {
		t.Errorf("Expected log to contain 'GET', got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/style.css", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /style.css, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_JS(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/script.js", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /script.js, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_Image(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/image.png", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /image.png, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_Favicon(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/favicon.ico", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /favicon.ico, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_Health(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/health", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /health, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_Ping(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/ping", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /ping, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_AssetsFolder(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/assets/image.jpg", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /assets/image.jpg, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_Filtered_StaticFolder(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	// Capture logs
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	buf.Reset() // Clear buffer for each test

	// Act
	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, err := test.NewRequest("GET", "/static/style.css", test.NewRequestOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	logOutput := buf.String()
	if logOutput != "" {
		t.Errorf("Expected empty log for /static/style.css, got %s", logOutput)
	}
}

func TestLogRequestMiddleware_RedactsCredentialQueryValues(t *testing.T) {
	// Arrange
	app := testutils.Setup()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	app.SetLogger(logger)

	handler := LogRequestMiddleware(app).GetHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	secrets := []string{
		"once-secret-value",
		"session-token-value",
		"provider-key-value",
		"mcp-header-secret",
		"password-value",
	}
	req, err := test.NewRequest(
		"GET",
		"/auth/authknight/callback?once=once-secret-value&token=session-token-value"+
			"&api_key=provider-key-value&mcp_secret=mcp-header-secret&password=password-value&safe=visible",
		test.NewRequestOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Referer",
		"https://example.test/login?next=%2Fdashboard&authorization=session-token-value")

	// Act
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	logOutput := buf.String()
	for _, secret := range secrets {
		if strings.Contains(logOutput, secret) {
			t.Errorf("Expected secret %q to be redacted, got %s", secret, logOutput)
		}
	}
	if !strings.Contains(logOutput, "once=[redacted]") {
		t.Errorf("Expected redacted once parameter, got %s", logOutput)
	}
	if !strings.Contains(logOutput, "safe=visible") {
		t.Errorf("Expected non-sensitive query value to remain visible, got %s", logOutput)
	}
}

func TestRedactedRequestURI(t *testing.T) {
	req, err := test.NewRequest(
		"GET",
		"/auth/authknight/callback?once=once-secret-value&safe=visible",
		test.NewRequestOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	redacted := redactedRequestURI(req)
	if strings.Contains(redacted, "once-secret-value") {
		t.Fatalf("expected request URI secret to be redacted, got %s", redacted)
	}
	if !strings.Contains(redacted, "once=[redacted]") ||
		!strings.Contains(redacted, "safe=visible") {
		t.Fatalf("unexpected redacted request URI: %s", redacted)
	}
}
