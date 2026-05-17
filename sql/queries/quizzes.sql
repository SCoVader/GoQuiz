-- name: CreateQuiz :exec
insert into "quizzes"("id", "created_at", "updated_at", "name")
values(
?,
datetime("now", "localtime"),
datetime("now", "localtime"),
?
);

-- name: CreateQuestion :exec
insert into "questions"("id", "number", "created_at", "updated_at", "body", "quiz_id")
values(
?,
?,
datetime("now", "localtime"),
datetime("now", "localtime"),
?,
?
);


-- name: CreateAnswer :exec
insert into "answers"("id", "number", "created_at", "updated_at", "body", "is_correct", "question_id")
values(
?,
?,
datetime("now", "localtime"),
datetime("now", "localtime"),
?,
?,
?
);

-- name: GetQuizzes :many
select "name", "created_at", "updated_at"
from "quizzes"
order by "name" asc;

-- name: GetQuizByName :one
select * from "quizzes"
where "name"=?;

-- name: GetQuizById :one
select * from "quizzes"
where "id"=?;

-- name: GetQuestions :many
select * from "questions"
where "quiz_id"=?
order by "number" asc;

-- name: GetAnswers :many
select * from "answers"
where "question_id"=?
order by "number" asc;