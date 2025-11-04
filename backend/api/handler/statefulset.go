package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListStatefulSets 列出 StatefulSets
func ListStatefulSets(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	statefulsets, err := config.K8sClient.AppsV1().StatefulSets(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(statefulsets.Items),
		Items: statefulsets.Items,
	}))
}

// GetStatefulSet 获取单个 StatefulSet
func GetStatefulSet(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	statefulset, err := config.K8sClient.AppsV1().StatefulSets(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(statefulset))
}

// CreateStatefulSet 创建 StatefulSet
func CreateStatefulSet(c *gin.Context) {
	var statefulset appsv1.StatefulSet

	if err := c.ShouldBindJSON(&statefulset); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	result, err := config.K8sClient.AppsV1().StatefulSets(statefulset.Namespace).Create(c, &statefulset, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(result))
}

// UpdateStatefulSet 更新 StatefulSet
func UpdateStatefulSet(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var statefulset appsv1.StatefulSet
	if err := c.ShouldBindJSON(&statefulset); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	statefulset.Name = name
	statefulset.Namespace = namespace

	result, err := config.K8sClient.AppsV1().StatefulSets(namespace).Update(c, &statefulset, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// DeleteStatefulSet 删除 StatefulSet
func DeleteStatefulSet(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.AppsV1().StatefulSets(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "StatefulSet deleted successfully"}))
}
