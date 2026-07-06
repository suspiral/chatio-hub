# 代码同步快速指南

## 📦 当前待提交的修改

### Bug 修复
1. ✅ **Bug #1**: DASHSCOPE_API_KEY 配置识别
   - `backend/internal/config/config.go`

2. ✅ **Bug #2**: 文档列表 API deleted_at 错误
   - `backend/internal/repository/knowledge.go`

3. ✅ **Bug #3**: DeepSeek tool_calls 缺少 type 字段
   - `backend/internal/ai/provider.go`
   - `backend/internal/agent/runtime.go`

### 新增文档
- `BUG_FIXED_DOCUMENT_UPLOAD.md` - Bug #1 修复记录
- `BUG3_DEEPSEEK_TOOL_CALL_TYPE.md` - Bug #3 修复记录
- `TEST_COMPLETE_REPORT.md` - 完整测试报告
- `DEPLOYMENT.md` - 部署方案文档
- `.github/workflows/deploy.yml` - 自动部署配置
- `scripts/deploy.sh` - 部署脚本
- `scripts/quick-push.sh` - 快速提交脚本

---

## 🚀 立即同步到服务器

### 方案 1: 手动提交推送(推荐新手)

```bash
# 1. 查看修改
git status
git diff backend/internal/config/config.go

# 2. 暂存所有修改
git add backend/internal/ai/provider.go
git add backend/internal/agent/runtime.go
git add backend/internal/config/config.go
git add backend/internal/repository/knowledge.go
git add .github/workflows/deploy.yml
git add scripts/
git add *.md

# 3. 提交
git commit -m "fix: 修复 3 个关键 Bug + 添加自动部署

- fix: 支持 DASHSCOPE_API_KEY 配置(Bug #1)
- fix: 删除 documents 表 deleted_at 错误查询(Bug #2)
- fix: DeepSeek tool_calls 添加 type 字段(Bug #3)
- feat: 添加 GitHub Actions 自动部署
- docs: 添加完整部署文档和测试报告
"

# 4. 推送
git push origin main
```

---

### 方案 2: 快速脚本(一键提交)

```bash
bash scripts/quick-push.sh "fix: 修复 embedding/API/工具调用 3 个 Bug"
```

脚本会自动:
1. 显示修改列表
2. 确认后暂存所有文件
3. 提交并推送到 GitHub

---

## 🤖 自动部署到服务器

### 设置 GitHub Actions(一次性配置)

#### 1. 生成 SSH 密钥
```bash
ssh-keygen -t ed25519 -C "deploy@chatio-hub" -f chatio_deploy
```

得到两个文件:
- `chatio_deploy` (私钥)
- `chatio_deploy.pub` (公钥)

#### 2. 公钥添加到服务器
```bash
# 查看公钥
cat chatio_deploy.pub

# SSH 到服务器
ssh root@your-server-ip

# 添加公钥
echo "公钥内容粘贴到这里" >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

#### 3. 私钥添加到 GitHub

访问: https://github.com/suuuuuu-1/chatio-hub/settings/secrets/actions

点击 **New repository secret**,添加:

| Name | Value |
|------|-------|
| `SSH_PRIVATE_KEY` | chatio_deploy 文件内容(整个私钥) |
| `SERVER_HOST` | 服务器 IP 或域名 |
| `SERVER_USER` | `root` (或其他 SSH 用户) |
| `SERVER_PORT` | `22` (默认,可选) |

#### 4. 测试自动部署

```bash
# 提交任意修改触发部署
echo "test" >> README.md
git add README.md
git commit -m "test: 测试自动部署"
git push origin main

# 查看部署进度
# https://github.com/suuuuuu-1/chatio-hub/actions
```

GitHub Actions 会自动:
1. 检测到 push
2. SSH 到服务器
3. `git pull origin main`
4. `docker-compose up -d --build`
5. 完成!

---

## 📋 日常开发流程

### 1. 本地修改代码
```bash
# 在 VSCode 或你喜欢的编辑器修改代码
```

### 2. 本地测试
```bash
# 重启服务测试
docker-compose up -d --build backend worker

# 查看日志
docker-compose logs -f backend worker

# 测试功能
curl http://localhost:8080/api/system/health
```

### 3. 提交推送
```bash
# 方式 A: 手动
git add .
git commit -m "feat: 添加某功能"
git push origin main

# 方式 B: 快速脚本
bash scripts/quick-push.sh "feat: 添加某功能"
```

### 4. 自动部署
- GitHub Actions 自动部署到服务器(约 1-2 分钟)
- 查看进度: https://github.com/suuuuuu-1/chatio-hub/actions

---

## 🔧 手动服务器部署(不用 Actions)

如果不想配置 GitHub Actions,可以手动 SSH 到服务器:

```bash
# SSH 登录
ssh root@your-server-ip

# 进入项目目录
cd /opt/chatio-hub

# 拉取最新代码
git pull origin main

# 重新构建
docker-compose up -d --build backend worker

# 查看状态
docker-compose ps
docker-compose logs -f backend worker
```

或者用部署脚本:
```bash
# 本地触发远程部署
bash scripts/deploy.sh remote root@your-server-ip
```

---

## ⚠️ 注意事项

### 1. 环境变量分离

**本地 (.env.local)**:
```bash
DASHSCOPE_API_KEY=sk-local-test-key
DATABASE_URL=postgresql://chatio:dev@localhost:5432/chatio_hub
```

**服务器 (.env)**:
```bash
DASHSCOPE_API_KEY=sk-prod-real-key
DATABASE_URL=postgresql://chatio:prod@postgres:5432/chatio_hub
```

**不要提交 .env 文件到 git!**

### 2. 数据库备份

服务器部署前备份:
```bash
docker-compose exec postgres pg_dump -U chatio chatio_hub > backup_$(date +%Y%m%d_%H%M%S).sql
```

### 3. 回滚方案

如果新版本有问题:
```bash
# 服务器上
cd /opt/chatio-hub
git log --oneline -10  # 查看历史
git checkout <上一个好的 commit hash>
docker-compose up -d --build backend worker
```

---

## 🎯 下一步行动

### 立即执行:

1. **提交当前修改**
   ```bash
   bash scripts/quick-push.sh "fix: 修复 embedding + API + tool_calls 3个Bug"
   ```

2. **配置 GitHub Actions**(可选)
   - 生成 SSH 密钥
   - 添加到服务器和 GitHub Secrets
   - 推送代码自动触发部署

3. **启动 Docker Desktop**
   - 测试 Bug #3 修复是否生效
   - 验证 AI 对话正常
   - 测试 RAG 检索功能

4. **服务器首次部署**
   ```bash
   # SSH 到服务器
   ssh root@your-server-ip
   
   # 克隆代码
   cd /opt
   git clone https://github.com/suuuuuu-1/chatio-hub.git
   cd chatio-hub
   
   # 配置环境
   cp .env.example .env
   nano .env  # 修改 API keys
   
   # 启动
   docker-compose up -d
   ```

---

## 📞 快速命令参考

```bash
# 提交推送
bash scripts/quick-push.sh "提交消息"

# 远程部署
bash scripts/deploy.sh remote root@your-server-ip

# 查看服务器日志
ssh root@your-server-ip "cd /opt/chatio-hub && docker-compose logs -f backend"

# 查看本地日志
docker-compose logs -f backend worker

# 健康检查
curl http://localhost:8080/api/system/health  # 本地
curl http://your-server-ip:8080/api/system/health  # 服务器
```

---

选择你喜欢的方式,现在就可以同步代码了! 🚀
