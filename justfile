default:
    @just --list

# 開発サーバー起動
dev:
    air

# Docker起動
up:
    docker compose up -d

# Docker停止
down:
    docker compose down

# ログ確認
logs:
    docker compose logs -f

# sqlcコード生成
generate:
    sqlc generate

# テスト
test:
    go test ./...

# フォーマット
fmt:
    go fmt ./...

# 静的解析
vet:
    go vet ./...

# ビルド
build:
    go build -o bin/server ./cmd/server

# DBコンテナに入る
db:
    docker compose exec db bash

# PostgreSQLに接続する
psql:
    docker compose exec db psql -U user -d myapp