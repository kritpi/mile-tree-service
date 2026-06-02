package main

import (
	"fmt"
	"os"

	"github.com/kritpi/mile-tree-service/api/internal/server"
)

// @title Mile Tree Service API
// @version 1.0
// @host localhost:8080
// @BasePath /api/v1
// @schemes http
func main() {
	err := server.Run()
	if err != nil {
		fmt.Errorf("Failed to run server: %+v", err)
		os.Exit(1)
	}
}
