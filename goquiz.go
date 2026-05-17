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

type Quiz struct {
	Name      string
	Questions []Question
}

type Question struct {
	Body             string
	Answers          []string
	RightAnswerIndex int
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("PLATFORM nust be set")
	}

	db, err := sql.Open("sqlite", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}

	dbQueries := database.New(db)

	apiCfg := &apiConfig{
		db:       db,
		dbq:      dbQueries,
		platform: platform,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", handlerReadiness)
	mux.HandleFunc("POST /api/quizzes", apiCfg.HandlerQuizzesCreate)
	mux.HandleFunc("GET /api/quizzes", apiCfg.HandlerQuizzesGetAll)
	mux.HandleFunc("GET /api/quizzes/{id}", apiCfg.HandlerQuizzesGetByName)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Printf("Starting server at %s\n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
