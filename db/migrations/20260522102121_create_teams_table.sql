-- +goose Up
CREATE TABLE teams (
    team_id SMALLSERIAL PRIMARY KEY,
    team_name VARCHAR(50) NOT NULL,
    team_point SMALLINT DEFAULT 0
);

-- +goose Down
DROP TABLE teams;