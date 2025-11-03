package app

import (
	"github.com/Asparagusssa/PERX/config"
	"github.com/Asparagusssa/PERX/internal/http"
)

func RunApp(cfg config.ServerConfigInterface) {
	server := http.NewServer(cfg)
	if err := server.Start(); err != nil {
		panic(err)
	}
}
