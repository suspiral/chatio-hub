#!/bin/bash
set -e

echo "========================================="
echo "  ChatioHub 快速部署"
echo "========================================="
echo ""

# 远程部署模式
if [ "$1" == "remote" ]; then
    SERVER_HOST="${2:-root@your-server-ip}"
    echo "🚀 远程部署到: $SERVER_HOST"
    echo ""

    # SSH 到服务器执行部署
    ssh "$SERVER_HOST" << 'ENDSSH'
        cd /opt/chatio-hub || exit 1
        bash scripts/deploy.sh local
ENDSSH
    exit 0
fi

echo "📥 拉取最新代码..."
git pull origin main

echo ""
echo "🔍 检查环境变量..."
if [ ! -f .env ]; then
    echo "❌ .env 文件不存在"
    echo "请先复制 .env.example 并配置:"
    echo "  cp .env.example .env"
    echo "  nano .env"
    exit 1
fi

echo "✅ .env 文件存在"
echo ""

echo "🏗️  重新构建服务..."
docker-compose up -d --build backend worker

echo ""
echo "⏳ 等待服务启动..."
sleep 5

echo ""
echo "✅ 检查服务状态..."
docker-compose ps

echo ""
echo "🔍 检查健康..."
curl -s http://localhost:8080/api/system/health | head -100

echo ""
echo ""
echo "========================================="
echo "  ✅ 部署完成!"
echo "========================================="
echo ""
echo "📊 实时日志: docker-compose logs -f backend worker"
echo "🔍 健康检查: curl http://localhost:8080/api/system/health"
echo "🌐 前端地址: http://localhost:5173"
echo ""
