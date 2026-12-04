// The Otellix demo is a Laravel Go application whose users each get a daily
// budget for LLM calls. Run it with `go run .`, and run its console
// commands, such as `go run . otellix:spend`, the same way.
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
