package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListEvents 列出事件
func ListEvents(c *gin.Context) {
	namespace := c.Param("name") // 使用 :name 参数，与 namespaces 路由一致
	fieldSelector := c.DefaultQuery("fieldSelector", "")

	listOptions := metav1.ListOptions{}
	if fieldSelector != "" {
		listOptions.FieldSelector = fieldSelector
	}

	events, err := config.K8sClient.CoreV1().Events(namespace).List(c, listOptions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(events.Items),
		Items: events.Items,
	}))
}
