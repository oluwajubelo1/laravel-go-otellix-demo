package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	otellixlaravel "github.com/oluwajubelo1/otellix/integrations/laravelgo"

	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

// Options configures the application. main.go runs it, and the tests build
// the same application from it.
func Options() laravel.Options {
	return laravel.Options{
		// Otellix charges each LLM call to the signed-in user, and holds them
		// to the budget that OTELLIX_USER_LIMIT sets in .env.
		Packages: []laravel.Package{otellixlaravel.New()},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
		},
		// The demo's users live in memory, so it needs no database.
		Users:     []laravel.UserProvider{laravel.Users[models.User](models.DemoUsers{})},
		Views:     resources.Views,
		Services:  laravel.BuildServices(services.New),
		Listeners: listeners.All,
	}
}
