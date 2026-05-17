package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/SCoVader/GoQuiz/internal/database"
	"github.com/google/uuid"
)

func GetRandomUUID() ([]byte, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		log.Printf("Error while generating random uuid %v", err)
		return []byte{}, err
	}

	return id.MarshalBinary()

}

func (cfg *apiConfig) HandlerQuizzesCreate(w http.ResponseWriter, r *http.Request) {
	tx, err := cfg.db.BeginTx(r.Context(), &sql.TxOptions{
		Isolation: sql.LevelDefault,
		ReadOnly:  false,
	})
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	defer tx.Rollback()

	id, err := GetRandomUUID()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	test_quiz := Quiz{
		Name:      "Test quiz",
		Questions: []Question{},
	}
	qtx := cfg.dbq.WithTx(tx)
	qtx.CreateQuiz(r.Context(), database.CreateQuizParams{
		ID:   id,
		Name: test_quiz.Name,
	})

	for q_idx, question := range test_quiz.Questions {
		qId, err := GetRandomUUID()
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		qtx.CreateQuestion(r.Context(), database.CreateQuestionParams{
			ID:     qId,
			Number: int64(q_idx),
			Body:   question.Body,
			QuizID: id,
		})
		for a_idx, answer := range question.Answers {
			aId, err := GetRandomUUID()
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			isCorrect := a_idx == question.RightAnswerIndex
			var isCorrectInt int64
			isCorrectInt = 0
			if isCorrect {
				isCorrectInt = 1
			}
			qtx.CreateAnswer(r.Context(), database.CreateAnswerParams{
				ID:         aId,
				Number:     int64(a_idx),
				Body:       answer,
				IsCorrect:  isCorrectInt,
				QuestionID: qId,
			})
		}
	}

	tx.Commit()

	http.Redirect(w, r, "/quizzes/", http.StatusCreated)

}
