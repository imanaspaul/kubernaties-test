package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	app_env := os.Getenv("APP_ENV")
	if app_env == "" {
		app_env = "development"
	}

	db_password := os.Getenv("DB_PASSWORD")

	if db_password == "" {
		db_password = "default_password"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response := fmt.Sprintf("Hello, Golang! Here are the secret values from configmap. Environment: %s, DB Password: %s", app_env, db_password)
		w.Write([]byte(response))
	})

	http.ListenAndServe(":8080", nil)
}
