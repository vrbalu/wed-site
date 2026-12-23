package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := loadDotEnv(".env"); err != nil {
		log.Fatalf("load .env: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", landingHandler)
	mux.HandleFunc("/rsvp", rsvpHandler)
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	mux.HandleFunc("/static/wedding.ics", calendarHandler)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/admin/login", adminLoginHandler)
	mux.HandleFunc("/admin/allergies.csv", adminHandler)
	mux.HandleFunc("/admin", adminHandler)
	mux.HandleFunc("/admin/responses", adminHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf(
		"Wedding RSVP running on http://localhost:%s",
		port,
	)

	log.Fatal(
		http.ListenAndServe(":"+port, mux),
	)
}

func loadDotEnv(path string) error {
	if err := godotenv.Load(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
