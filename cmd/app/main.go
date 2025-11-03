package main

import (
	"flag"
	"github.com/Asparagusssa/PERX/config"
	"github.com/Asparagusssa/PERX/internal/app"
)

func main() {
	maxWorker := flag.Int64("semaphore", 5, "maximum number of parallel workers")
	flag.Parse()

	cfg := config.NewServerConfig(*maxWorker)

	app.RunApp(cfg)
}
