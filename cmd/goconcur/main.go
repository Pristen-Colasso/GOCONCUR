package main

import (
	"os"

	"github.com/Pristen-Colasso/GOCONCUR/internal/cli"
)

const version = "0.3.0"

func main() {
	app := cli.NewApp(version)
	os.Exit(app.Run(os.Args[1:]))
}
