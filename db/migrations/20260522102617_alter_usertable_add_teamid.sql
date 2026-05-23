-- +goose Up

ALTER TABLE users
ADD COLUMN team_id SMALLINT;

ALTER TABLE users
ADD CONSTRAINT fk_users_team
FOREIGN KEY (team_id)
REFERENCES teams(team_id)
ON DELETE SET NULL;


-- +goose Down

ALTER TABLE users
DROP CONSTRAINT fk_users_team;

ALTER TABLE users
DROP COLUMN team_id;