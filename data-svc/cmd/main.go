package main

import (
	"data-svc/internal"
)

func main() {
	srv := &internal.Server{
		Service: internal.Calculator{},
	}
	err := srv.Run()
	if err != nil {
		panic(err)
	}
}
