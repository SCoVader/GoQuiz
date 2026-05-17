package main

import (
	"database/sql"

	"github.com/SCoVader/GoQuiz/internal/database"
)

type apiConfig struct {
	platform string
	db       *sql.DB
	dbq      *database.Queries
}
