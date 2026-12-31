-- +goose up
CREATE TABLE frases (
    ID INTEGER PRIMARY KEY,
    Frase TEXT NOT NULL UNIQUE
);

-- +goose down
DROP TABLE frases;