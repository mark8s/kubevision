package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListConfigMaps 列出 ConfigMaps
func ListConfigMaps(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	configmaps, err := config.K8sClient.CoreV1().ConfigMaps(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(configmaps.Items),
		Items: configmaps.Items,
	}))
}

// GetConfigMap 获取单个 ConfigMap
func GetConfigMap(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	configmap, err := config.K8sClient.CoreV1().ConfigMaps(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(configmap))
}

// CreateConfigMap 创建 ConfigMap
func CreateConfigMap(c *gin.Context) {
	var configmap corev1.ConfigMap

	if err := c.ShouldBindJSON(&configmap); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	result, err := config.K8sClient.CoreV1().ConfigMaps(configmap.Namespace).Create(c, &configmap, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// UpdateConfigMap 更新 ConfigMap
func UpdateConfigMap(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var configmap corev1.ConfigMap
	if err := c.ShouldBindJSON(&configmap); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	configmap.Name = name
	configmap.Namespace = namespace

	result, err := config.K8sClient.CoreV1().ConfigMaps(namespace).Update(c, &configmap, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// DeleteConfigMap 删除 ConfigMap
func DeleteConfigMap(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.CoreV1().ConfigMaps(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "ConfigMap deleted successfully"}))
}
