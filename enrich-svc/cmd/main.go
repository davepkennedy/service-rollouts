package main

import (
	"enrich-svc/internal"
	"os"
)

func main() {
	dataSvcURL := os.Getenv("DATA_SVC_URL")
	if dataSvcURL == "" {
		dataSvcURL = "http://localhost:9090"
	}

	srv := &internal.Server{Service: internal.NewCalculator(4, dataSvcURL)}

	err := srv.Run()
	if err != nil {
		panic(err)
	}
}
