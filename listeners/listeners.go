package listeners

import laravel "go.laravel.com"

// All lists the application's event listeners.
var All = []laravel.Listener{
	laravel.Listen(LogBudgetExceeded),
}
