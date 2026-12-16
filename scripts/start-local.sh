#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Redis
if ! redis-cli ping >/dev/null 2>&1; then
  redis-server --daemonize yes --bind 127.0.0.1 --port 6379 --dir /tmp --logfile /tmp/redis.log
fi

# MySQL 8.4 via Docker
if ! sudo docker ps --format '{{.Names}}' | grep -q '^commission-mysql$'; then
  sudo docker start commission-mysql 2>/dev/null ||   sudo docker run -d --name commission-mysql     -e MYSQL_ROOT_PASSWORD=rootpass     -e MYSQL_DATABASE=commission     -e MYSQL_USER=commission     -e MYSQL_PASSWORD=commission     -p 3306:3306 mysql:8.4     --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci
fi

for i in $(seq 1 40); do
  sudo docker exec commission-mysql mysqladmin ping -h127.0.0.1 -uroot -prootpass --silent 2>/dev/null && break
  sleep 2
done

cd "$ROOT/backend"
if [[ ! -x ./bin/server ]]; then
  go build -o ./bin/server ./cmd/server
fi
pkill -f "$ROOT/backend/bin/server" 2>/dev/null || true
nohup ./bin/server > /tmp/commission-backend.log 2>&1 &

cd "$ROOT/frontend"
pkill -f 'vite --host 0.0.0.0 --port 5173' 2>/dev/null || true
nohup npm run dev -- --host 0.0.0.0 --port 5173 > /tmp/commission-frontend.log 2>&1 &

echo "backend: http://127.0.0.1:8080"
echo "frontend: http://127.0.0.1:5173"
echo "demo login: admin / admin123"
