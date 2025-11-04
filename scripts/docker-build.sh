#!/bin/bash

# Docker 镜像构建脚本

echo "🐳 开始构建 Docker 镜像..."

# 构建后端镜像
echo "📦 构建后端镜像..."
docker build -t kubevision-backend:latest ./backend
if [ $? -ne 0 ]; then
    echo "❌ 后端镜像构建失败"
    exit 1
fi

# 构建前端镜像
echo "🎨 构建前端镜像..."
docker build -t kubevision-frontend:latest ./frontend
if [ $? -ne 0 ]; then
    echo "❌ 前端镜像构建失败"
    exit 1
fi

echo ""
echo "✅ Docker 镜像构建完成！"
echo ""
echo "🎯 镜像列表:"
docker images | grep kubevision

