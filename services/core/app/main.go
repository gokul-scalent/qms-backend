package main

import (
	"os"

	"github.com/scalent.io/qms-backend/pkg/log"
)

func main() {

	err := initConfig()
	if err != nil {
		log.Error("core>app: config load failed: "+err.Error(), "")
		os.Exit(1)
	}

	// Fail fast: a nil registry would otherwise panic in StartServer.
	registry, err := initServer(&config)
	if err != nil {
		log.Error("core>app: server init failed: "+err.Error(), "")
		os.Exit(1)
	}

	err = registry.StartServer()
	if err != nil {
		log.Error("core>app: server stopped: "+err.Error(), "")
		os.Exit(1)
	}
}
