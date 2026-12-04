package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/chat"
	"app/handlers/sessions"
)

// Web registers the demo's pages.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", chat.Show).Name("home")

	// The demo has no passwords: pick a user, and you're them.
	route.Post("/sign-in/{user}", sessions.Store)
	route.Post("/sign-out", sessions.Destroy)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/ask", chat.Ask)
	})
}
