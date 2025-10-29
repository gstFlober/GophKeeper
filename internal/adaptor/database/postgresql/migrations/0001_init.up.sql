CREATE TABLE users (
                       id VARCHAR(36) PRIMARY KEY,
                       login VARCHAR(255) UNIQUE NOT NULL,
                       password_hash TEXT NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE secrets (
                         id VARCHAR(36) PRIMARY KEY,
                         user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                         type INTEGER NOT NULL,
                         data BYTEA NOT NULL,
                         meta TEXT,
                         version INTEGER DEFAULT 1,
                         created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_secrets_user_id ON secrets(user_id);
CREATE INDEX idx_secrets_user_id_type ON secrets(user_id, type);
CREATE INDEX idx_users_login ON users(login);
CREATE INDEX idx_secrets_updated_at ON secrets(updated_at);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_secrets_updated_at BEFORE UPDATE ON secrets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();


./bin/client secret create \
--type login_password \
--data '{"login":"demo@example.com","password":"demopass"}' \
--meta "Демо аккаунт" \
--key "demo-key-123"

./bin/client secret list --token "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNTRmMTAyN2YtNGQwZS00YTk2LThmM2EtNWFlMWY3MDAwYWY4IiwiZXhwIjoxNzYxNzU5NDMwLCJpYXQiOjE3NjE2NzMwMzB9.0u1EjhA4X0CbBYLxlEHWhaPfd5O_TUIHW6m0RtX3S5o" \

