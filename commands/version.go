package commands

import (
	"context"

	"go.laravel.com/console"
)

// Set by scripts/build.sh...
var BuildVersion = "dev"

// Version prints the version the binary was built from.
type Version struct{}

func (*Version) Name() string        { return "version" }
func (*Version) Description() string { return "Display the application version" }

func (*Version) Run(ctx context.Context, c *console.Console) error {
	c.Line(BuildVersion)

	return nil
}
