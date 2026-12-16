package main

import (
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	options := bootstrap.Options()
	if err := prepare(&options); err != nil {
		fmt.Fprintln(os.Stderr, "makkas:", err)
		os.Exit(1)
	}

	laravel.Run(options)
}
