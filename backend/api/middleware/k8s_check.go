package middleware

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

// K8sConnectionCheck 检查 K8s 连接的中间件
func K8sConnectionCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 跳过健康检查接口
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/api/v1/health" {
			c.Next()
			return
		}

		// 检查 K8s 客户端是否已初始化
		if config.K8sClient == nil {
			c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "Kubernetes 集群未连接，请检查集群连接和 kubeconfig 配置"))
			c.Abort()
			return
		}

		c.Next()
	}
}
