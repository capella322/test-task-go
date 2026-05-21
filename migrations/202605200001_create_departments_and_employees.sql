-- +goose Up
CREATE TABLE departments (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT departments_name_not_empty CHECK (length(btrim(name)) > 0)
);

CREATE UNIQUE INDEX departments_unique_root_name ON departments (name) WHERE parent_id IS NULL;
CREATE UNIQUE INDEX departments_unique_parent_name ON departments (parent_id, name) WHERE parent_id IS NOT NULL;

CREATE TABLE employees (
    id BIGSERIAL PRIMARY KEY,
    department_id BIGINT NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    full_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    hired_at DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employees_full_name_not_empty CHECK (length(btrim(full_name)) > 0),
    CONSTRAINT employees_position_not_empty CHECK (length(btrim(position)) > 0)
);

CREATE INDEX employees_department_id_idx ON employees (department_id);

-- +goose Down
DROP TABLE employees;
DROP TABLE departments;
