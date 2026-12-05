-- +goose Up
DROP TABLE IF EXISTS subscriptions;

-- +goose Down
SELECT 1;
