package handler

import (
	"io"
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListPods 列出 Pods
func ListPods(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")
	labelSelector := c.DefaultQuery("labelSelector", "")

	listOptions := metav1.ListOptions{}
	if labelSelector != "" {
		listOptions.LabelSelector = labelSelector
	}

	pods, err := config.K8sClient.CoreV1().Pods(namespace).List(c, listOptions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(model.PageResponse{
		Total: len(pods.Items),
		Items: pods.Items,
	}))
}

// GetPod 获取单个 Pod
func GetPod(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	pod, err := config.K8sClient.CoreV1().Pods(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(pod))
}

// DeletePod 删除 Pod
func DeletePod(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	err := config.K8sClient.CoreV1().Pods(namespace).Delete(c, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Pod deleted successfully"}))
}

// GetPodLogs 获取 Pod 日志
func GetPodLogs(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	container := c.DefaultQuery("container", "")
	tailLines := int64(100)

	podLogOpts := corev1.PodLogOptions{
		Container: container,
		TailLines: &tailLines,
	}

	req := config.K8sClient.CoreV1().Pods(namespace).GetLogs(name, &podLogOpts)
	podLogs, err := req.Stream(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	defer podLogs.Close()

	logs, err := io.ReadAll(podLogs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"logs": string(logs)}))
}

// GetPodEvents 获取 Pod 事件
func GetPodEvents(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	// 获取 Pod 相关的事件
	events, err := config.K8sClient.CoreV1().Events(namespace).List(c, metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + name,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(events.Items))
}

// GetPodDetail 获取 Pod 详细信息（包含事件）
func GetPodDetail(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	// 获取 Pod 信息
	pod, err := config.K8sClient.CoreV1().Pods(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}

	// 获取 Pod 事件
	events, err := config.K8sClient.CoreV1().Events(namespace).List(c, metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + name,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 组合返回
	result := map[string]interface{}{
		"pod":    pod,
		"events": events.Items,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}
