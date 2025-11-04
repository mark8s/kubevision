#!/bin/bash

# KubeVision 构建脚本

echo "🔨 开始构建 KubeVision..."

# 构建后端
echo "📦 构建后端..."
cd backend
go build -o ../kubevision main.go
if [ $? -ne 0 ]; then
    echo "❌ 后端构建失败"
    exit 1
fi
cd ..

# 构建前端
echo "🎨 构建前端..."
cd frontend
npm run build
if [ $? -ne 0 ]; then
    echo "❌ 前端构建失败"
    exit 1
fi
cd ..

echo ""
echo "✅ 构建完成！"
echo ""
echo "📁 输出文件:"
echo "   后端: ./kubevision"
echo "   前端: ./frontend/dist"

