-- +goose Up
CREATE TABLE tasks (
    task_id SMALLSERIAL PRIMARY KEY,
    user_id SMALLINT NOT NULL,
    
    title VARCHAR(255) NOT NULL,
    description TEXT,

    status VARCHAR(20),
    priority VARCHAR(20),
    due_date TIMESTAMP,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,

    CONSTRAINT fk_tasks_user
        FOREIGN KEY (user_id)
        REFERENCES users(user_id)
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE tasks;