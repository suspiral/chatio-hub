#!/bin/bash

# 快速提交和推送当前修改
# 用法: bash scripts/quick-push.sh "修复描述"

if [ -z "$1" ]; then
    echo "❌ 请提供 commit 消息"
    echo "用法: bash scripts/quick-push.sh \"fix: 修复某问题\""
    exit 1
fi

COMMIT_MSG="$1"

echo "========================================="
echo "  快速提交和推送"
echo "========================================="
echo ""

echo "📋 当前修改:"
git status --short

echo ""
read -p "确认提交这些修改? (y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "❌ 取消提交"
    exit 1
fi

echo ""
echo "📦 暂存修改..."
git add -A

echo ""
echo "✍️  提交..."
git commit -m "$COMMIT_MSG"

echo ""
echo "🚀 推送到 GitHub..."
git push origin main

echo ""
echo "========================================="
echo "  ✅ 完成!"
echo "========================================="
echo ""
echo "GitHub 仓库: https://github.com/suuuuuu-1/chatio-hub"
echo ""
if [ -f .github/workflows/deploy.yml ]; then
    echo "🤖 GitHub Actions 将自动部署到服务器"
    echo "查看进度: https://github.com/suuuuuu-1/chatio-hub/actions"
fi
