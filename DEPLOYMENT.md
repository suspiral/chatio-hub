# 代码同步与部署方案

## 当前生产更新方式

生产仓库位于 `/home/ubuntu/chatio-hub`，服务器可以直接访问公开的 GitHub 仓库，不需要上传源码包或安装代理。

从本地执行：

```powershell
.\scripts\deploy.ps1
```

等价的 SSH 命令：

```bash
ssh tencent-vps "cd /home/ubuntu/chatio-hub && git pull --ff-only origin main && bash scripts/deploy.sh"
```

脚本会依次执行：

1. 从 `origin/main` 拉取并进行 fast-forward 更新。
2. 使用 Docker Compose 构建并更新全部服务。
3. 检查后端 readiness 和前端首页。
4. 输出最终 commit 与容器状态。

服务器只允许 Nginx 对外提供 80/443。Backend 和 Frontend 绑定在 `127.0.0.1`，PostgreSQL 与 Redis 不发布宿主机端口。

如果服务器无法访问 Go 官方模块源，可在服务器 `.env` 中设置 `GOPROXY=https://goproxy.cn,direct`。该配置只影响镜像构建，不需要安装系统代理。

## 当前状态

- **本地环境**: Windows 开发环境 (Docker Desktop)
- **服务器环境**: 腾讯云 VPS (计划部署)
- **代码仓库**: https://github.com/suuuuuu-1/chatio-hub.git
- **当前分支**: main

---

## 一、推荐方案:Git + Docker 自动部署

### 工作流程
```
本地开发 → commit → push → 服务器 pull → 自动重启
```

### 优点
✅ 代码版本可追溯
✅ 多人协作友好
✅ 回滚方便
✅ 自动化部署

---

## 二、Git 工作流

### 1. 本地开发流程

#### 每次修改后提交
```bash
# 1. 查看修改
git status
git diff

# 2. 暂存修改
git add backend/internal/ai/provider.go
git add backend/internal/agent/runtime.go
git add backend/internal/config/config.go
git add backend/internal/repository/knowledge.go

# 3. 提交(带清晰的 commit message)
git commit -m "fix: 修复 DashScope embedding 配置识别问题

- 添加 getEmbeddingAPIKey() 函数支持多 provider
- 支持 DASHSCOPE_API_KEY/OPENAI_API_KEY/JINA_API_KEY
- 修复文档列表 API deleted_at 字段错误
- 修复 DeepSeek tool_calls 缺少 type 字段
"

# 4. 推送到 GitHub
git push origin main
```

#### Commit Message 规范
```
<type>: <subject>

<body>

类型(type):
- feat: 新功能
- fix: Bug 修复
- docs: 文档修改
- refactor: 代码重构
- test: 测试相关
- chore: 构建/工具配置
```

### 2. 分支策略(可选,适合多人协作)

```
main          生产环境(服务器直接部署)
  ↑
develop       开发环境(本地测试通过后合并)
  ↑
feature/*     功能分支(开发新功能)
hotfix/*      紧急修复
```

**简化版(单人开发)**:
```
main          直接在 main 开发和部署
feature/*     大功能单独开分支测试
```

---

## 三、服务器部署方案

### 方案 A: 手动部署(简单直接)

#### 服务器初始配置
```bash
# SSH 登录服务器
ssh root@your-server-ip

# 1. 安装 Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh

# 2. 安装 Docker Compose
curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose

# 3. 克隆代码
cd /opt
git clone https://github.com/suuuuuu-1/chatio-hub.git
cd chatio-hub

# 4. 配置环境变量
cp .env.example .env
nano .env
# 修改:
#   DASHSCOPE_API_KEY=sk-xxx
#   DEEPSEEK_API_KEY=sk-xxx
#   数据库密码等

# 5. 启动服务
docker-compose up -d

# 6. 检查状态
docker-compose ps
docker-compose logs -f
```

#### 每次更新代码
```bash
# SSH 登录服务器
ssh root@your-server-ip

cd /opt/chatio-hub

# 1. 拉取最新代码
git pull origin main

# 2. 重新构建(如果有代码变更)
docker-compose up -d --build backend worker

# 3. 如果修改了前端
docker-compose up -d --build frontend

# 4. 查看日志确认正常
docker-compose logs -f backend worker
```

---

### 方案 B: GitHub Actions 自动部署(推荐)

#### 1. 创建部署密钥

```bash
# 本地生成 SSH 密钥
ssh-keygen -t ed25519 -C "deploy@chatio-hub" -f ~/.ssh/chatio_deploy

# 添加到服务器
cat ~/.ssh/chatio_deploy.pub
# 复制内容,SSH 到服务器:
ssh root@your-server-ip
echo "公钥内容" >> ~/.ssh/authorized_keys

# 私钥添加到 GitHub Secrets
cat ~/.ssh/chatio_deploy
# 复制内容到 GitHub → Settings → Secrets → Actions → New secret
# Name: SSH_PRIVATE_KEY
# Value: 私钥内容
```

#### 2. 创建 GitHub Actions 工作流

创建 `.github/workflows/deploy.yml`:

```yaml
name: Deploy to Production

on:
  push:
    branches: [main]
  workflow_dispatch:  # 允许手动触发

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Deploy to server
        uses: appleboy/ssh-action@v1.0.0
        with:
          host: ${{ secrets.SERVER_HOST }}
          username: ${{ secrets.SERVER_USER }}
          key: ${{ secrets.SSH_PRIVATE_KEY }}
          script: |
            cd /opt/chatio-hub
            git pull origin main
            docker-compose up -d --build backend worker
            docker-compose ps
            echo "✅ 部署完成"
```

#### 3. 配置 GitHub Secrets

GitHub 仓库 → Settings → Secrets and variables → Actions → New repository secret

添加:
- `SERVER_HOST`: 服务器 IP 或域名
- `SERVER_USER`: SSH 用户名(通常是 root)
- `SSH_PRIVATE_KEY`: 部署密钥(私钥内容)

#### 4. 触发部署

```bash
# 本地提交代码
git add .
git commit -m "fix: 修复某问题"
git push origin main

# GitHub Actions 自动:
# 1. 检测到 push
# 2. SSH 到服务器
# 3. git pull
# 4. docker-compose up -d --build
# 5. 完成!
```

---

## 四、快速部署脚本

创建 `scripts/deploy.sh`:

```bash
#!/bin/bash
set -e

echo "========================================="
echo "  ChatioHub 快速部署"
echo "========================================="
echo ""

# 检查是否在服务器上
if [ ! -f /.dockerenv ] && [ ! -f /run/.containerenv ]; then
    if [ "$1" == "remote" ]; then
        SERVER_HOST="${2:-root@your-server-ip}"
        echo "🚀 远程部署到: $SERVER_HOST"
        
        # SSH 到服务器执行部署
        ssh "$SERVER_HOST" "cd /opt/chatio-hub && bash scripts/deploy.sh local"
        exit 0
    fi
fi

echo "📥 拉取最新代码..."
git pull origin main

echo "🔍 检查环境变量..."
if [ ! -f .env ]; then
    echo "❌ .env 文件不存在,请先配置"
    exit 1
fi

echo "🏗️  重新构建服务..."
docker-compose up -d --build backend worker

echo "⏳ 等待服务启动..."
sleep 5

echo "✅ 检查服务状态..."
docker-compose ps

echo ""
echo "========================================="
echo "  部署完成!"
echo "========================================="
echo ""
echo "查看日志: docker-compose logs -f"
echo "健康检查: curl http://localhost:8080/api/system/health"
```

使用:
```bash
# 本地构建测试
bash scripts/deploy.sh

# 远程部署(从本地触发服务器部署)
bash scripts/deploy.sh remote root@your-server-ip
```

---

## 五、环境变量管理

### 本地开发 (.env.local)
```bash
# .env.local (不提交到 git)
EMBEDDING_PROVIDER=dashscope
DASHSCOPE_API_KEY=sk-xxx-local
DEEPSEEK_API_KEY=sk-xxx-local
DATABASE_URL=postgresql://chatio:password@localhost:5432/chatio_hub
```

### 服务器生产 (.env)
```bash
# .env (服务器上,不提交到 git)
EMBEDDING_PROVIDER=dashscope
DASHSCOPE_API_KEY=sk-xxx-prod
DEEPSEEK_API_KEY=sk-xxx-prod
DATABASE_URL=postgresql://chatio:prod-password@postgres:5432/chatio_hub
```

### .gitignore 配置
```
.env
.env.local
.env.production
*.key
*.pem
```

---

## 六、回滚方案

### 回滚到上一个版本
```bash
# 服务器上
cd /opt/chatio-hub

# 1. 查看提交历史
git log --oneline -10

# 2. 回滚到指定版本
git checkout <commit-hash>

# 3. 重新构建
docker-compose up -d --build backend worker

# 4. 确认正常后,切回 main 或保持
git checkout main  # 或保持在旧版本
```

### Docker 镜像回滚
```bash
# 查看历史镜像
docker images | grep chatio-hub

# 回滚到旧镜像
docker-compose stop backend worker
docker tag chatio-hub-backend:old chatio-hub-backend:latest
docker-compose up -d backend worker
```

---

## 七、监控和日志

### 实时日志
```bash
# 所有服务
docker-compose logs -f

# 特定服务
docker-compose logs -f backend
docker-compose logs -f worker

# 最近 100 行
docker-compose logs --tail 100 backend
```

### 健康检查
```bash
# 服务状态
curl http://localhost:8080/api/system/health

# 数据库连接
docker-compose exec postgres psql -U chatio -d chatio_hub -c "SELECT 1;"

# Redis 连接
docker-compose exec redis redis-cli ping
```

### 自动监控(可选)
使用 Prometheus + Grafana 监控服务健康状态。

---

## 八、推荐工作流(完整示例)

### 修复 Bug 的完整流程

```bash
# === 本地开发 ===

# 1. 确保在最新代码
git pull origin main

# 2. 创建功能分支(可选)
git checkout -b fix/deepseek-tool-type

# 3. 修改代码
# 编辑 backend/internal/ai/provider.go
# 编辑 backend/internal/agent/runtime.go

# 4. 本地测试
docker-compose up -d --build backend worker
docker-compose logs -f worker
# 测试 AI 对话是否正常

# 5. 提交代码
git add backend/internal/ai/provider.go
git add backend/internal/agent/runtime.go
git commit -m "fix: DeepSeek tool_calls 缺少 type 字段

- 添加 Type 字段到 ai.ToolCall 结构
- 设置 Type='function' 在构造 assistantCalls 时
- 修复 DeepSeek API 400 错误(missing field type)
"

# 6. 推送到 GitHub
git push origin fix/deepseek-tool-type

# 7. 创建 Pull Request(可选)
# GitHub 上创建 PR: fix/deepseek-tool-type → main

# 8. 合并到 main
git checkout main
git merge fix/deepseek-tool-type
git push origin main

# === 服务器部署 ===

# 自动部署(如果配置了 GitHub Actions)
# → GitHub Actions 自动触发部署

# 手动部署
ssh root@your-server-ip
cd /opt/chatio-hub
git pull origin main
docker-compose up -d --build backend worker
docker-compose logs -f backend worker

# 验证
curl http://localhost:8080/api/system/health
# 前端测试对话功能

# === 完成 ===
```

---

## 九、常见问题

### Q1: 代码冲突怎么办?
```bash
# 拉取时冲突
git pull origin main
# 手动解决冲突文件
git add .
git commit -m "merge: 解决冲突"
git push origin main
```

### Q2: 忘记 .env 配置导致服务启动失败?
```bash
# 检查环境变量
docker-compose config

# 重新配置
nano .env
docker-compose up -d --build
```

### Q3: 数据库迁移怎么处理?
```bash
# 如果有 SQL 迁移文件
docker-compose exec postgres psql -U chatio -d chatio_hub -f /path/to/migration.sql
```

---

## 十、总结

### 推荐配置
1. **本地开发**: Git + Docker Desktop
2. **代码管理**: GitHub(私有仓库)
3. **自动部署**: GitHub Actions
4. **监控**: Docker logs + 健康检查

### 下一步
- [ ] 提交当前所有修复到 GitHub
- [ ] 配置服务器环境
- [ ] 设置 GitHub Actions 自动部署
- [ ] 测试完整部署流程
- [ ] 添加监控和告警

---

**立即开始**: 先把本地修改提交到 GitHub!
