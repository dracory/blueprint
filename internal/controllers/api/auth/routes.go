package auth

import (
	"project/internal/app"

	"github.com/dracory/rtr"
)

// Routes registers the token authentication API. Login is public. Logout is
// also public because it validates and expires the presented token itself;
// putting it behind the API middleware would make logout of an expired token
// impossible without improving security.
func Routes(application app.AppInterface) []rtr.RouteInterface {
	return []rtr.RouteInterface{
		rtr.PostJSON("/api/auth/login", NewLoginController(application).Handler).
			SetName("API > Auth > Login"),
		rtr.PostJSON("/api/auth/logout", NewLogoutController(application).Handler).
			SetName("API > Auth > Logout"),
	}
}
