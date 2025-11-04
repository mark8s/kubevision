package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListNodes 列出所有节点
func ListNodes(c *gin.Context) {
	nodes, err := config.K8sClient.CoreV1().Nodes().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nodes.Items))
}

// GetNode 获取单个节点
func GetNode(c *gin.Context) {
	name := c.Param("name")

	node, err := config.K8sClient.CoreV1().Nodes().Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(node))
}
