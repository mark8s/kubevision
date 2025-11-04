package main

import (
	"kubevision/backend/api/router"
	"kubevision/backend/config"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	if err := config.InitConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}

	// 初始化 K8s 客户端
	if err := config.InitK8sClient(); err != nil {
		log.Printf("⚠️  Warning: Failed to initialize K8s client: %v", err)
		log.Println("============================================================")
		log.Println("  Kubernetes 集群连接失败！")
		log.Println("  请确保:")
		log.Println("  1. 本地有可访问的 Kubernetes 集群（如 minikube, kind, Docker Desktop 等）")
		log.Println("  2. kubeconfig 文件配置正确（默认位置: ~/.kube/config）")
		log.Println("  3. 或设置 KUBECONFIG 环境变量指向你的 kubeconfig 文件")
		log.Println("")
		log.Println("  快速启动本地集群:")
		log.Println("    - Docker Desktop: 启用 Kubernetes")
		log.Println("    - minikube: minikube start")
		log.Println("    - kind: kind create cluster")
		log.Println("============================================================")
		log.Println("")
		log.Println("⚠️  服务将继续运行，但 API 调用会失败")
		log.Println("")
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 配置 CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 设置路由
	router.SetupRouter(r)

	// 启动服务器
	log.Println("KubeVision backend is running on :8000")
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
