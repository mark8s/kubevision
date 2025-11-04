package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListDeployments 列出 Deployments
func ListDeployments(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	deployments, err := config.K8sClient.AppsV1().Deployments(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(deployments.Items),
		Items: deployments.Items,
	}))
}

// GetDeployment 获取单个 Deployment
func GetDeployment(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	deployment, err := config.K8sClient.AppsV1().Deployments(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(deployment))
}

// CreateDeployment 创建 Deployment
func CreateDeployment(c *gin.Context) {
	var deployment appsv1.Deployment

	if err := c.ShouldBindJSON(&deployment); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	result, err := config.K8sClient.AppsV1().Deployments(deployment.Namespace).Create(c, &deployment, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// UpdateDeployment 更新 Deployment
func UpdateDeployment(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var deployment appsv1.Deployment
	if err := c.ShouldBindJSON(&deployment); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	// 确保名称和命名空间正确
	deployment.Name = name
	deployment.Namespace = namespace

	result, err := config.K8sClient.AppsV1().Deployments(namespace).Update(c, &deployment, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// DeleteDeployment 删除 Deployment
func DeleteDeployment(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.AppsV1().Deployments(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Deployment deleted successfully"}))
}

// ScaleDeployment 扩缩容 Deployment
func ScaleDeployment(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var req struct {
		Replicas int32 `json:"replicas" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	deployment, err := config.K8sClient.AppsV1().Deployments(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	deployment.Spec.Replicas = &req.Replicas
	result, err := config.K8sClient.AppsV1().Deployments(namespace).Update(c, deployment, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// RestartDeployment 重启 Deployment (通过更新注解实现滚动重启)
func RestartDeployment(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	deployment, err := config.K8sClient.AppsV1().Deployments(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	// 通过更新 annotation 触发滚动重启
	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations = make(map[string]string)
	}
	deployment.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = metav1.Now().String()

	result, err := config.K8sClient.AppsV1().Deployments(namespace).Update(c, deployment, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}
