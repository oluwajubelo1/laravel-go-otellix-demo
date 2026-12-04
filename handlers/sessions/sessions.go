package sessions

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Store signs in as the demo user that the URL names.
func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	user, err := models.DemoUsers{}.Find(r, strconv.FormatInt(id, 10))
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Abort(404)
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
