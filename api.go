package main

import (
	"github.com/SCoVader/GoQuiz/internal/database"
)

type apiConfig struct {
	platform string
	db       *database.Queries
}
