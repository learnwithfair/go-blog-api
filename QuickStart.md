# 1. Install deps
go mod tidy

# 2. Configure env
cp .env.example .env   # then edit with your DB creds

# 3. Start with Docker (easiest)
docker compose up -d

# 4. Or run locally (PostgreSQL must be running)
go run ./cmd/main.go