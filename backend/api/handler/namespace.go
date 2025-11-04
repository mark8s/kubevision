package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListNamespaces 列出所有命名空间
func ListNamespaces(c *gin.Context) {
	namespaces, err := config.K8sClient.CoreV1().Namespaces().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(namespaces.Items))
}

// GetNamespace 获取单个命名空间
func GetNamespace(c *gin.Context) {
	name := c.Param("name")

	namespace, err := config.K8sClient.CoreV1().Namespaces().Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(namespace))
}

// CreateNamespace 创建命名空间
func CreateNamespace(c *gin.Context) {
	var req struct {
		Name   string            `json:"name" binding:"required"`
		Labels map[string]string `json:"labels"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	namespace := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:   req.Name,
			Labels: req.Labels,
		},
	}

	result, err := config.K8sClient.CoreV1().Namespaces().Create(c, namespace, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// DeleteNamespace 删除命名空间
func DeleteNamespace(c *gin.Context) {
	name := c.Param("name")

	err := config.K8sClient.CoreV1().Namespaces().Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Namespace deleted successfully"}))
}
