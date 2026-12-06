// Package health provides the unauthenticated deployment health endpoint.
package health

import (
	"net/http"

	"project/internal/app"
	"project/internal/buildinfo"

	"github.com/dracory/api"
	"github.com/dracory/rtr"
)

// HealthController serves the public deployment fingerprint used to verify
// which build is live after a deployment.
type HealthController struct {
	application app.AppInterface
}

// NewHealthController constructs a health controller.
func NewHealthController(application app.AppInterface) *HealthController {
	return &HealthController{application: application}
}

// Handler returns the deployment identity as JSON. It is intentionally
// unauthenticated and contains no secrets or internal paths.
func (c *HealthController) Handler(w http.ResponseWriter, r *http.Request) string {
	return api.SuccessWithData("ok", buildinfo.Info()).ToString()
}

// Routes returns the health routes.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	return []rtr.RouteInterface{
		rtr.GetJSON("/api/health", NewHealthController(application).Handler),
	}
}
