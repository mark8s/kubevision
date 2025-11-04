package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListServices 列出 Services
func ListServices(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	services, err := config.K8sClient.CoreV1().Services(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(services.Items),
		Items: services.Items,
	}))
}

// GetService 获取单个 Service
func GetService(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	service, err := config.K8sClient.CoreV1().Services(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(service))
}

// CreateService 创建 Service
func CreateService(c *gin.Context) {
	var service corev1.Service

	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	result, err := config.K8sClient.CoreV1().Services(service.Namespace).Create(c, &service, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// UpdateService 更新 Service
func UpdateService(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var service corev1.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	service.Name = name
	service.Namespace = namespace

	result, err := config.K8sClient.CoreV1().Services(namespace).Update(c, &service, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// DeleteService 删除 Service
func DeleteService(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.CoreV1().Services(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Service deleted successfully"}))
}
