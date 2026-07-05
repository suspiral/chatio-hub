# ChatioHub 部署清单(腾讯云 VPS)

## 服务器信息
- IP: 122.51.231.119
- OS: Ubuntu 24.04.4 LTS
- 内存: 3.6GB
- 方式: SSH 手动部署

---

## 首次部署(一次性操作)

### 1. SSH 连接服务器
```bash
ssh tencent-vps
# 或 ssh ubuntu@122.51.231.119
```

### 2. 安装 Docker + Docker Compose
```bash
# 安装 Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# 当前用户加入 docker 组(免 sudo)
sudo usermod -aG docker $USER
newgrp docker  # 立即生效,或重新登录

# 安装 Docker Compose(V2,集成到 docker cli)
sudo apt update
sudo apt install -y docker-compose-plugin

# 验证
docker --version         # 应显示 Docker version 27.x.x
docker compose version   # 应显示 Docker Compose version v2.x.x
```

### 3. 克隆项目
```bash
cd ~
git clone https://github.com/你的GitHub用户名/chatio-hub.git
cd chatio-hub
```

### 4. 配置环境变量
```bash
# 创建生产配置
cat > .env.production <<'EOF'
# === 核心配置(必须改) ===
APP_ENV=production
ADMIN_TOKEN=your-secure-admin-token-here-change-me
ENCRYPTION_KEY=your-32-byte-base64-encryption-key-here

# === OpenAI Embedding(必须填真实 key) ===
OPENAI_API_KEY=sk-你的真实OpenAI_API_key

# 如果服务器在国内无 VPN,回退 Jina:
# EMBEDDING_PROVIDER=jina
# JINA_API_KEY=jina_你的key
EMBEDDING_PROVIDER=openai
EMBEDDING_MODEL=text-embedding-3-small
EMBEDDING_DIMENSIONS=768

# === AI Providers(可选,后台添加) ===
# 留空即可,后台 UI 添加 provider + API key
OPENAI_API_KEY_CHAT=sk-可选-用于聊天的key
ANTHROPIC_API_KEY=sk-ant-可选

# === CORS(允许访问的域名) ===
CORS_ALLOWED_ORIGINS=http://122.51.231.119:5173,http://localhost:5173

# === 数据库(docker-compose 自动创建,不用改) ===
POSTGRES_USER=chatio
POSTGRES_PASSWORD=chatio-dev-password
POSTGRES_DB=chatio
DATABASE_URL=postgres://chatio:chatio-dev-password@postgres:5432/chatio?sslmode=disable

# === Redis(不用改) ===
REDIS_ADDR=redis:6379
REDIS_DB=0

# === 代理(可选,国内访问 OpenAI 需要) ===
# 如果装了 clash/v2ray,填宿主机代理地址
# HTTP_PROXY=http://172.17.0.1:7890
# HTTPS_PROXY=http://172.17.0.1:7890
# NO_PROXY=localhost,127.0.0.1,postgres,redis
EOF

# 编辑配置
vim .env.production  # 或 nano .env.production

# 必须改的:
# 1. ADMIN_TOKEN(改成强密码)
# 2. ENCRYPTION_KEY(生成方式见下)
# 3. OPENAI_API_KEY(填真实 key)
```

**生成 ENCRYPTION_KEY**(32 字节 base64):
```bash
openssl rand -base64 32
# 复制输出,粘贴到 .env.production 的 ENCRYPTION_KEY
```

### 5. 启动服务
```bash
# 使用生产配置启动(docker-compose 会自动读 .env.production)
docker compose --env-file .env.production up -d --build

# 查看状态
docker compose ps
# 应该看到 5 个容器都是 Up 状态:
# - chatio-hub-backend-1
# - chatio-hub-worker-1
# - chatio-hub-frontend-1
# - chatio-hub-postgres-1
# - chatio-hub-redis-1

# 查看日志
docker compose logs -f backend worker  # Ctrl+C 退出
```

### 6. 健康检查
```bash
# 检查 backend API
curl http://localhost:8080/api/system/health
# 应返回: {"status":"ok"}

# 检查前端
curl http://localhost:5173
# 应返回 HTML

# 检查数据库
docker compose exec postgres psql -U chatio -d chatio -c '\dt'
# 应列出所有表(conversations, messages, faqs, knowledge_chunks 等)
```

### 7. 开放防火墙端口(腾讯云控制台)
登录腾讯云控制台 → 云服务器 → 安全组 → 添加规则:
- **5173**(HTTP,前端):来源 `0.0.0.0/0`,允许
- **8080**(HTTP,后端 API):来源 `0.0.0.0/0`,允许
- **22**(SSH):来源 `你的本地IP`,允许(别开放给全网)

或命令行(如果用 ufw):
```bash
sudo ufw allow 5173/tcp
sudo ufw allow 8080/tcp
sudo ufw status
```

### 8. 访问应用
- **前端**: http://122.51.231.119:5173
- **后端 API**: http://122.51.231.119:8080/api/system/health
- **Admin Token**: 你在 .env.production 设的 ADMIN_TOKEN

---

## 后续更新(改代码后)

### 本地开发 → 推送
```bash
# 本地机器
git add -A
git commit -m "fix: xxx"
git push origin main
```

### 服务器拉取 → 重启
```bash
# SSH 到服务器
ssh tencent-vps
cd ~/chatio-hub

# 拉取最新代码
git pull origin main

# 重建改动的服务(只重启 backend/worker/frontend,数据库不动)
docker compose --env-file .env.production up -d --build backend worker frontend

# 查看日志确认
docker compose logs -f backend worker
```

**提示**:如果只改前端,只重启 frontend;如果只改后端,只重启 backend worker。

---

## 可选:Nginx 反向代理 + HTTPS

### 安装 Nginx
```bash
sudo apt update
sudo apt install -y nginx certbot python3-certbot-nginx
```

### 配置反向代理
```bash
sudo vim /etc/nginx/sites-available/chatio-hub
```

写入(假设你有域名 `chatio.example.com`,没域名就用 IP):
```nginx
server {
    listen 80;
    server_name 122.51.231.119;  # 或你的域名

    # 前端
    location / {
        proxy_pass http://127.0.0.1:5173;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 后端 API + WebSocket
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /ws {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}
```

启用配置:
```bash
sudo ln -s /etc/nginx/sites-available/chatio-hub /etc/nginx/sites-enabled/
sudo nginx -t  # 测试配置
sudo systemctl restart nginx
```

### 申请 HTTPS(如果有域名)
```bash
sudo certbot --nginx -d chatio.example.com
# 按提示操作,自动配置 HTTPS + 证书自动续期
```

访问: `https://chatio.example.com`(或 `http://122.51.231.119` 如果没域名)

---

## 故障排查

### 1. 容器启动失败
```bash
docker compose logs backend worker  # 看错误日志
docker compose ps  # 看哪个容器挂了
docker compose restart backend  # 重启单个服务
```

### 2. 数据库连接失败
```bash
# 检查 postgres 是否跑起来
docker compose ps postgres
docker compose logs postgres

# 手动连接测试
docker compose exec postgres psql -U chatio -d chatio
```

### 3. OpenAI API 调用失败(国内)
```bash
# 检查代理配置
docker compose exec backend env | grep PROXY

# 测试代理
docker compose exec backend curl -I https://api.openai.com
# 如果失败,需要配 HTTP_PROXY 或回退 Jina
```

### 4. 端口被占用
```bash
sudo ss -tuln | grep -E ':(5173|8080)'
# 如果有其他进程占用,kill 或改 docker-compose.yml 端口映射
```

---

## 监控 & 维护

### 查看资源占用
```bash
docker stats  # 实时 CPU/内存
df -h         # 磁盘空间
free -h       # 内存
```

### 清理 Docker 垃圾
```bash
docker system prune -a  # 删除未使用的镜像/容器/网络
```

### 备份数据库
```bash
docker compose exec postgres pg_dump -U chatio chatio > backup-$(date +%F).sql
```

### 查看日志
```bash
docker compose logs -f --tail=100 backend worker  # 最近 100 行,实时滚动
```

---

## 回滚

如果新版本有问题,回退旧版本:
```bash
cd ~/chatio-hub
git log --oneline  # 找到上一个可用的 commit
git checkout <commit-hash>
docker compose --env-file .env.production up -d --build
```

恢复到最新:
```bash
git checkout main
git pull origin main
docker compose --env-file .env.production up -d --build
```

---

## 安全 Checklist

- [x] ADMIN_TOKEN 改成强密码(不是默认值)
- [x] ENCRYPTION_KEY 用 openssl 随机生成
- [x] SSH 只允许你的 IP(不开放给全网)
- [x] .env.production 不提交到 git(.gitignore 已排除)
- [x] 腾讯云安全组限制端口来源
- [ ] (可选)Nginx HTTPS 证书
- [ ] (可选)fail2ban 防 SSH 暴力破解

---

## 成本估算(腾讯云)

- **VPS**(2核4GB):¥60-100/月
- **域名**(可选):¥50-100/年
- **HTTPS 证书**:Let's Encrypt 免费
- **OpenAI API**:$5 试用额度(250 万 tokens,够演示)

**求职期总成本**:¥200-300(3 个月)

---

## 面试展示 URL

部署完成后,简历可以写:
- **在线 Demo**: http://122.51.231.119:5173(或你的域名)
- **源码**: https://github.com/你的用户名/chatio-hub
- **文档**: README.md

面试官可以直接访问体验,比只看代码更有说服力。
