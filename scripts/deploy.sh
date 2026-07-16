#!/usr/bin/env bash

set -Eeuo pipefail

BRANCH="${CHATIOHUB_BRANCH:-main}"
REPO_DIR="${CHATIOHUB_REPO_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"

fail() {
  printf '部署失败: %s\n' "$1" >&2
  exit 1
}

cd "$REPO_DIR"

command -v git >/dev/null 2>&1 || fail "未安装 git"
command -v docker >/dev/null 2>&1 || fail "未安装 Docker"
docker compose version >/dev/null 2>&1 || fail "Docker Compose 插件不可用"

if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  fail "服务器存在未提交的已跟踪文件修改，请先处理后再部署"
fi

if [ ! -f .env ]; then
  fail "缺少 .env，请先根据 .env.example 配置生产环境"
fi

set -a
# shellcheck disable=SC1091
. ./.env
set +a

if [ "${APP_ENV:-}" = "production" ]; then
  [ -n "${POSTGRES_PASSWORD:-}" ] || fail "生产环境缺少 POSTGRES_PASSWORD"
  [ -n "${ADMIN_TOKEN:-}" ] || fail "生产环境缺少 ADMIN_TOKEN"
  [ "${ADMIN_TOKEN}" != "dev-admin-token" ] || fail "生产环境不能使用默认 ADMIN_TOKEN"
  [ -n "${ENCRYPTION_KEY:-}" ] || fail "生产环境缺少 ENCRYPTION_KEY"
  [ "${#ENCRYPTION_KEY}" -eq 32 ] || fail "生产环境 ENCRYPTION_KEY 必须为 32 字节"
  [ "${ENCRYPTION_KEY}" != "0123456789abcdef0123456789abcdef" ] || fail "生产环境不能使用默认 ENCRYPTION_KEY"
  [ -n "${CORS_ALLOWED_ORIGINS:-}" ] || fail "生产环境缺少 CORS_ALLOWED_ORIGINS"
  [ "${CORS_ALLOWED_ORIGINS}" != "*" ] || fail "生产环境 CORS_ALLOWED_ORIGINS 不能为通配符"
fi

printf '拉取 origin/%s...\n' "$BRANCH"
git fetch origin "$BRANCH"
git merge --ff-only "origin/$BRANCH"

printf '预构建应用镜像...\n'
docker compose build backend worker frontend

if [ "${APP_ENV:-}" = "production" ] && docker ps --format '{{.Names}}' | grep -qx 'chatio-hub-postgres'; then
  printf '同步 PostgreSQL 角色密码...\n'
  cat <<'SQL' | docker exec \
    -e CHATIOHUB_DB_USER="${POSTGRES_USER:-chatio}" \
    -e CHATIOHUB_DB_PASSWORD="${POSTGRES_PASSWORD}" \
    -i chatio-hub-postgres psql -U "${POSTGRES_USER:-chatio}" -d postgres -v ON_ERROR_STOP=1
\getenv db_user CHATIOHUB_DB_USER
\getenv db_password CHATIOHUB_DB_PASSWORD
SELECT format('ALTER ROLE %I PASSWORD %L', :'db_user', :'db_password') \gexec
SQL
fi

printf '切换到新容器...\n'
docker compose up -d --no-build --remove-orphans

printf '等待后端就绪...\n'
curl --fail --silent --show-error \
  --retry 12 --retry-delay 5 --retry-connrefused --retry-all-errors \
  http://127.0.0.1:8080/api/system/ready >/dev/null

printf '等待前端就绪...\n'
curl --fail --silent --show-error \
  --retry 12 --retry-delay 5 --retry-connrefused --retry-all-errors \
  http://127.0.0.1:5173/ >/dev/null

printf '部署完成，当前版本: '
git rev-parse --short HEAD
docker compose ps
