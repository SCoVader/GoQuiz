-- +goose Up
create table "quizzes" (
    "id" blob primary key unique not null, 
    "created_at" datetime not null,
    "updated_at" datetime not null,
    "name" text not null
);
create table "questions" (
    "id" blob primary key unique not null,
    "number" integer not null,
    "created_at" datetime not null,
    "updated_at" datetime not null, 
    "body" text not null,
    "quiz_id" blob not null references "quizzes"("id") on delete cascade
);
create table "answers" (
    "id" blob primary key unique not null,
    "number" integer not null,
    "created_at" datetime not null,
    "updated_at" datetime not null, 
    "body" text not null, 
    "is_correct" integer not null,
    "question_id" blob not null references "questions"("id") on delete cascade
);

-- +goose Down
drop table if exists quizzes;
drop table if exists questions;
drop table if exists answers;