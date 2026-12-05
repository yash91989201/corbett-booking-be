-- +goose Up
-- Staff accounts: global role, agent WhatsApp number, and the expiry of a
-- manager-issued temporary password. Role is NULL for customer accounts.
ALTER TABLE users ADD COLUMN role TEXT NULL;
ALTER TABLE users ADD COLUMN whatsapp_number TEXT NULL;
ALTER TABLE users ADD COLUMN temporary_password_expires_at TIMESTAMPTZ NULL;
ALTER TABLE users ADD CONSTRAINT users_role_check
    CHECK (role IN ('super_admin', 'admin', 'agent'));
CREATE UNIQUE INDEX idx_users_super_admin ON users (role) WHERE role = 'super_admin';
CREATE INDEX idx_users_role ON users (role) WHERE role IS NOT NULL;

-- A restricted session may only read the account, change the password and
-- sign out until the temporary password is replaced.
ALTER TABLE sessions ADD COLUMN purpose TEXT NOT NULL DEFAULT 'normal';
ALTER TABLE sessions ADD CONSTRAINT sessions_purpose_check
    CHECK (purpose IN ('normal', 'restricted'));

-- +goose Down
ALTER TABLE sessions DROP CONSTRAINT IF EXISTS sessions_purpose_check;
ALTER TABLE sessions DROP COLUMN IF EXISTS purpose;
DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_super_admin;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users DROP COLUMN IF EXISTS temporary_password_expires_at;
ALTER TABLE users DROP COLUMN IF EXISTS whatsapp_number;
ALTER TABLE users DROP COLUMN IF EXISTS role;
