#!/bin/bash

# KubeVision 开发环境启动脚本

echo "🚀 启动 KubeVision 开发环境..."

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go 未安装，请先安装 Go 1.21+"
    exit 1
fi

# 检查 Node.js 是否安装
if ! command -v node &> /dev/null; then
    echo "❌ 错误: Node.js 未安装，请先安装 Node.js 18+"
    exit 1
fi

# 检查 kubeconfig
if [ ! -f "$HOME/.kube/config" ] && [ -z "$KUBECONFIG" ]; then
    echo "⚠️  警告: 未找到 kubeconfig 文件，请确保有 Kubernetes 集群访问权限"
fi

# 启动后端
echo "📦 启动后端服务..."
cd backend
go run main.go &
BACKEND_PID=$!

# 等待后端启动
sleep 3

# 启动前端
echo "🎨 启动前端服务..."
cd ../frontend
npm run dev &
FRONTEND_PID=$!

echo ""
echo "✅ KubeVision 已启动！"
echo ""
echo "📍 访问地址:"
echo "   前端: http://localhost:5173"
echo "   后端: http://localhost:8000"
echo ""
echo "按 Ctrl+C 停止服务..."

# 捕获退出信号
trap "echo ''; echo '👋 停止服务...'; kill $BACKEND_PID $FRONTEND_PID; exit" INT TERM

# 等待
wait

