package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetClusterInfo 获取集群信息
func GetClusterInfo(c *gin.Context) {
	// 检查客户端是否已初始化
	if config.K8sClient == nil {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "Kubernetes 集群未连接，请检查 kubeconfig 配置"))
		return
	}

	nodes, err := config.K8sClient.CoreV1().Nodes().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "无法获取节点信息: "+err.Error()))
		return
	}

	namespaces, err := config.K8sClient.CoreV1().Namespaces().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	pods, err := config.K8sClient.CoreV1().Pods("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	deployments, err := config.K8sClient.AppsV1().Deployments("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	services, err := config.K8sClient.CoreV1().Services("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	info := map[string]interface{}{
		"nodes":       len(nodes.Items),
		"namespaces":  len(namespaces.Items),
		"pods":        len(pods.Items),
		"deployments": len(deployments.Items),
		"services":    len(services.Items),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(info))
}

// GetClusterVersion 获取集群版本
func GetClusterVersion(c *gin.Context) {
	version, err := config.K8sClient.Discovery().ServerVersion()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(version))
}
