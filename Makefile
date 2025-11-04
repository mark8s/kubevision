.PHONY: help backend frontend dev build clean install

help:
	@echo "KubeVision - Kubernetes 可视化管理平台"
	@echo ""
	@echo "可用命令:"
	@echo "  make install    - 安装所有依赖"
	@echo "  make dev        - 启动开发环境（前后端）"
	@echo "  make backend    - 启动后端服务"
	@echo "  make frontend   - 启动前端服务"
	@echo "  make build      - 构建生产版本"
	@echo "  make clean      - 清理构建文件"

install:
	@echo "安装后端依赖..."
	cd backend && go mod download
	@echo "安装前端依赖..."
	cd frontend && npm install
	@echo "依赖安装完成！"

backend:
	@echo "启动后端服务..."
	cd backend && go run main.go

frontend:
	@echo "启动前端服务..."
	cd frontend && npm run dev

dev:
	@echo "启动开发环境..."
	@make -j2 backend frontend

build:
	@echo "构建后端..."
	cd backend && go build -o ../kubevision main.go
	@echo "构建前端..."
	cd frontend && npm run build
	@echo "构建完成！"

clean:
	@echo "清理构建文件..."
	rm -rf frontend/dist
	rm -f kubevision
	rm -rf data
	@echo "清理完成！"
