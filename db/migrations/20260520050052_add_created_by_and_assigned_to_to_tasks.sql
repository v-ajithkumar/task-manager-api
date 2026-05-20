-- +goose Up

ALTER TABLE tasks
ADD COLUMN created_by SMALLINT,
ADD COLUMN assigned_to SMALLINT;

UPDATE tasks
SET
    created_by = user_id,
    assigned_to = user_id;

ALTER TABLE tasks
ALTER COLUMN created_by SET NOT NULL,
ALTER COLUMN assigned_to SET NOT NULL;

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_created_by
    FOREIGN KEY (created_by)
    REFERENCES users(user_id),

ADD CONSTRAINT fk_tasks_assigned_to
    FOREIGN KEY (assigned_to)
    REFERENCES users(user_id);

ALTER TABLE tasks
DROP COLUMN user_id;


-- +goose Down

ALTER TABLE tasks
ADD COLUMN user_id SMALLINT;

UPDATE tasks
SET user_id = created_by;

ALTER TABLE tasks
DROP CONSTRAINT fk_tasks_created_by,
DROP CONSTRAINT fk_tasks_assigned_to;

ALTER TABLE tasks
DROP COLUMN created_by,
DROP COLUMN assigned_to;

ALTER TABLE tasks
ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_user
    FOREIGN KEY (user_id)
    REFERENCES users(user_id);