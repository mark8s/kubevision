package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListDaemonSets 列出 DaemonSets
func ListDaemonSets(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	daemonsets, err := config.K8sClient.AppsV1().DaemonSets(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(daemonsets.Items),
		Items: daemonsets.Items,
	}))
}

// GetDaemonSet 获取单个 DaemonSet
func GetDaemonSet(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	daemonset, err := config.K8sClient.AppsV1().DaemonSets(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(daemonset))
}
