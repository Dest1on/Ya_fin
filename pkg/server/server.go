package server

import (
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

const defaultPort = "7540"

func Start(webDir string, password string) error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()
	api.Init(mux, password)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	return http.ListenAndServe(":"+port, mux)
}
