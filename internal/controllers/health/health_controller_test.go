package health

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"project/internal/buildinfo"
	"project/internal/testutils"
)

func TestHealthHandlerReturnsDeploymentIdentity(t *testing.T) {
	application := testutils.Setup()
	controller := NewHealthController(application)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/health", nil)
	body := controller.Handler(recorder, request)

	var payload struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("response is not valid JSON: %v\nbody: %s", err, body)
	}
	if payload.Status != "success" {
		t.Errorf("status = %q, want %q", payload.Status, "success")
	}

	info := buildinfo.Info()
	for _, key := range []string{"version", "commit", "build_time"} {
		if payload.Data[key] != info[key] {
			t.Errorf("data.%s = %q, want %q", key, payload.Data[key], info[key])
		}
	}
}

func TestHealthHandlerFallbackValues(t *testing.T) {
	info := buildinfo.Info()
	for _, key := range []string{"version", "commit", "build_time"} {
		if info[key] == "" {
			t.Errorf("buildinfo.%s is empty; endpoint must always report a value", key)
		}
	}
}
