package handler

import (
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetDashboardOverview 获取仪表板概览
func GetDashboardOverview(c *gin.Context) {
	// 获取节点信息
	nodes, err := config.K8sClient.CoreV1().Nodes().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 获取命名空间
	namespaces, err := config.K8sClient.CoreV1().Namespaces().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 获取所有 Pod
	pods, err := config.K8sClient.CoreV1().Pods("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 统计 Pod 状态
	podStats := map[string]int{
		"running":   0,
		"pending":   0,
		"failed":    0,
		"succeeded": 0,
		"unknown":   0,
	}

	for _, pod := range pods.Items {
		switch pod.Status.Phase {
		case corev1.PodRunning:
			podStats["running"]++
		case corev1.PodPending:
			podStats["pending"]++
		case corev1.PodFailed:
			podStats["failed"]++
		case corev1.PodSucceeded:
			podStats["succeeded"]++
		default:
			podStats["unknown"]++
		}
	}

	// 获取 Deployments
	deployments, err := config.K8sClient.AppsV1().Deployments("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 获取 Services
	services, err := config.K8sClient.CoreV1().Services("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 获取 StatefulSets
	statefulsets, err := config.K8sClient.AppsV1().StatefulSets("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 获取 DaemonSets
	daemonsets, err := config.K8sClient.AppsV1().DaemonSets("").List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	// 统计节点状态
	nodeStats := map[string]int{
		"ready":    0,
		"notReady": 0,
	}

	for _, node := range nodes.Items {
		ready := false
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
				ready = true
				break
			}
		}
		if ready {
			nodeStats["ready"]++
		} else {
			nodeStats["notReady"]++
		}
	}

	overview := map[string]interface{}{
		"nodes": map[string]interface{}{
			"total": len(nodes.Items),
			"stats": nodeStats,
		},
		"namespaces": len(namespaces.Items),
		"pods": map[string]interface{}{
			"total": len(pods.Items),
			"stats": podStats,
		},
		"deployments":  len(deployments.Items),
		"services":     len(services.Items),
		"statefulsets": len(statefulsets.Items),
		"daemonsets":   len(daemonsets.Items),
	}

	c.JSON(http.StatusOK, model.SuccessResponse(overview))
}

// GetResourceUsage 获取资源使用情况
func GetResourceUsage(c *gin.Context) {
	nodes, err := config.K8sClient.CoreV1().Nodes().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	var totalCPU, totalMemory int64
	var allocatableCPU, allocatableMemory int64

	nodeResources := make([]map[string]interface{}, 0)

	for _, node := range nodes.Items {
		cpu := node.Status.Capacity.Cpu().MilliValue()
		memory := node.Status.Capacity.Memory().Value()
		allocCPU := node.Status.Allocatable.Cpu().MilliValue()
		allocMemory := node.Status.Allocatable.Memory().Value()

		totalCPU += cpu
		totalMemory += memory
		allocatableCPU += allocCPU
		allocatableMemory += allocMemory

		nodeResources = append(nodeResources, map[string]interface{}{
			"name": node.Name,
			"capacity": map[string]interface{}{
				"cpu":    cpu,
				"memory": memory,
			},
			"allocatable": map[string]interface{}{
				"cpu":    allocCPU,
				"memory": allocMemory,
			},
		})
	}

	usage := map[string]interface{}{
		"cluster": map[string]interface{}{
			"totalCPU":          totalCPU,
			"totalMemory":       totalMemory,
			"allocatableCPU":    allocatableCPU,
			"allocatableMemory": allocatableMemory,
		},
		"nodes": nodeResources,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(usage))
}

// GetPodStatus 获取 Pod 状态统计
func GetPodStatus(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	pods, err := config.K8sClient.CoreV1().Pods(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	statusCount := make(map[string]int)
	podsByNamespace := make(map[string]int)

	for _, pod := range pods.Items {
		status := string(pod.Status.Phase)
		statusCount[status]++
		podsByNamespace[pod.Namespace]++
	}

	result := map[string]interface{}{
		"total":           len(pods.Items),
		"statusCount":     statusCount,
		"podsByNamespace": podsByNamespace,
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// GetNamespaceResources 获取命名空间资源统计
func GetNamespaceResources(c *gin.Context) {
	namespaces, err := config.K8sClient.CoreV1().Namespaces().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	nsResources := make([]map[string]interface{}, 0)

	for _, ns := range namespaces.Items {
		pods, _ := config.K8sClient.CoreV1().Pods(ns.Name).List(c, metav1.ListOptions{})
		deployments, _ := config.K8sClient.AppsV1().Deployments(ns.Name).List(c, metav1.ListOptions{})
		services, _ := config.K8sClient.CoreV1().Services(ns.Name).List(c, metav1.ListOptions{})
		configmaps, _ := config.K8sClient.CoreV1().ConfigMaps(ns.Name).List(c, metav1.ListOptions{})
		secrets, _ := config.K8sClient.CoreV1().Secrets(ns.Name).List(c, metav1.ListOptions{})

		nsResources = append(nsResources, map[string]interface{}{
			"namespace":   ns.Name,
			"pods":        len(pods.Items),
			"deployments": len(deployments.Items),
			"services":    len(services.Items),
			"configmaps":  len(configmaps.Items),
			"secrets":     len(secrets.Items),
			"createdAt":   ns.CreationTimestamp.Time,
		})
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nsResources))
}
