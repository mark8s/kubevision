package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListSecrets 列出 Secrets
func ListSecrets(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	secrets, err := config.K8sClient.CoreV1().Secrets(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(secrets.Items),
		Items: secrets.Items,
	}))
}

// GetSecret 获取单个 Secret
func GetSecret(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	secret, err := config.K8sClient.CoreV1().Secrets(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(secret))
}

// CreateSecret 创建 Secret
func CreateSecret(c *gin.Context) {
	var secret corev1.Secret

	if err := c.ShouldBindJSON(&secret); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	result, err := config.K8sClient.CoreV1().Secrets(secret.Namespace).Create(c, &secret, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// UpdateSecret 更新 Secret
func UpdateSecret(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var secret corev1.Secret
	if err := c.ShouldBindJSON(&secret); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	secret.Name = name
	secret.Namespace = namespace

	result, err := config.K8sClient.CoreV1().Secrets(namespace).Update(c, &secret, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// DeleteSecret 删除 Secret
func DeleteSecret(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.CoreV1().Secrets(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Secret deleted successfully"}))
}
