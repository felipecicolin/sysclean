package main

import (
	"os"

	app "github.com/felip/sysclean/internal/app"
)

var exit = os.Exit

func main() {
	exit(app.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
