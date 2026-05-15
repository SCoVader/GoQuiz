package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/SCoVader/GoQuiz/internal/database"
	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"
)

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}

	pltf := os.Getenv("PLATFORM")
	if pltf == "" {
		log.Fatal("PLATFORM nust be set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}

	dbQueries := database.New(db)

	apiCfg := &apiConfig{
		db:       dbQueries,
		platform: pltf,
	}

	mux := http.NewServeMux()
	mux.Handle("/healthz", http.FileServer(http.Dir("./static")))
	mux.HandleFunc("POST /api/quizzes", apiCfg.HandlerQuizzesCreate)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Printf("Starting server at %s\n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
