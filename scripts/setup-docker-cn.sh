#!/bin/bash
# Setup Docker + Docker Compose on Ubuntu Server (China Mirror)
# Usage: bash setup-docker-cn.sh

set -e  # Exit on error

echo "=== 安装 Docker + Docker Compose (国内镜像源) ==="
echo ""

# 1. 卸载旧版本(如果有)
echo "[1/6] 卸载旧版本 Docker..."
sudo apt-get remove -y docker docker-engine docker.io containerd runc 2>/dev/null || true

# 2. 更新包索引
echo "[2/6] 更新 apt 包索引..."
sudo apt-get update

# 3. 安装依赖
echo "[3/6] 安装依赖包..."
sudo apt-get install -y \
    ca-certificates \
    curl \
    gnupg \
    lsb-release

# 4. 添加 Docker 官方 GPG key (阿里云镜像)
echo "[4/6] 添加 Docker GPG key (阿里云镜像)..."
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://mirrors.aliyun.com/docker-ce/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

# 5. 添加 Docker 仓库 (阿里云镜像)
echo "[5/6] 添加 Docker apt 仓库 (阿里云镜像)..."
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://mirrors.aliyun.com/docker-ce/linux/ubuntu \
  $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# 6. 安装 Docker Engine + Compose Plugin
echo "[6/6] 安装 Docker Engine + Compose..."
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# 7. 启动 Docker 服务
echo ""
echo "启动 Docker 服务..."
sudo systemctl start docker
sudo systemctl enable docker

# 8. 将当前用户加入 docker 组(免 sudo)
echo ""
echo "将用户 $USER 加入 docker 组..."
sudo usermod -aG docker $USER

# 9. 配置 Docker 国内镜像加速
echo ""
echo "配置 Docker 镜像加速 (阿里云)..."
sudo mkdir -p /etc/docker
sudo tee /etc/docker/daemon.json > /dev/null <<EOF
{
  "registry-mirrors": [
    "https://docker.mirrors.ustc.edu.cn",
    "https://hub-mirror.c.163.com"
  ],
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "100m",
    "max-file": "3"
  }
}
EOF
sudo systemctl daemon-reload
sudo systemctl restart docker

# 10. 验证安装
echo ""
echo "=== 安装完成,验证版本 ==="
docker --version
docker compose version

echo ""
echo "✅ Docker 安装成功!"
echo ""
echo "⚠️  重要:你需要退出当前 SSH 会话并重新登录,docker 组权限才会生效。"
echo "    或者运行: newgrp docker"
echo ""
echo "测试 Docker:"
echo "    docker run hello-world"
echo ""
