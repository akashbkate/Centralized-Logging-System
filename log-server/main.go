package main

import (
	"fmt"
	"log"

	"log-server/routes"
)

func main() {
	if err := routes.Setup(); err != nil {
		log.Fatalf("failed to start routes: %v", err)
	}
	fmt.Println("log-server running (container) on :9001")
	select {} // block forever
}
