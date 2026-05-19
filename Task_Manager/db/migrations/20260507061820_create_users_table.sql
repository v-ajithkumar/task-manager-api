-- +goose Up
CREATE TABLE users (
    user_id SMALLSERIAL PRIMARY KEY,
    role_id SMALLINT NOT NULL,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    phone_number VARCHAR(15) NOT NULL,
    date_of_birth DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_users_role
    FOREIGN KEY (role_id)
    REFERENCES roles(role_id)
    ON DELETE RESTRICT
);

-- +goose Down
DROP TABLE users;