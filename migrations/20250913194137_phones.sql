-- +goose Up
-- +goose StatementBegin
CREATE TABLE phones
(
    id         SERIAL PRIMARY KEY,
    contact_id INT                NOT NULL,
    phone      VARCHAR(20) UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    FOREIGN KEY (contact_id) REFERENCES contacts (id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE phones;
-- +goose StatementEnd
