-- +goose Up
CREATE TABLE roles (
    role_id SMALLSERIAL PRIMARY KEY,
    role_name VARCHAR(50) UNIQUE NOT NULL
);

INSERT INTO roles (role_name)
VALUES
    ('admin'),
    ('user');

-- +goose Down
DROP TABLE roles;