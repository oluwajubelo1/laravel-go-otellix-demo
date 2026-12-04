package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var views embed.FS

// Views holds resources/views, embedded in the binary.
var Views, _ = fs.Sub(views, "views")
