package handler

import (
	"encoding/json"
	"kubevision/backend/config"
	"kubevision/backend/model"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// 内存中的告警存储（实际项目中应该使用数据库）
var (
	alerts       = make(map[string]*model.Alert)
	alertHistory = make([]*model.AlertHistory, 0)
	alertsMutex  sync.RWMutex
	historyMutex sync.RWMutex
)

// GetNodeMetrics 获取节点监控指标
func GetNodeMetrics(c *gin.Context) {
	if config.MetricsClient == nil {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "Metrics server not available"))
		return
	}

	nodeMetrics, err := config.MetricsClient.MetricsV1beta1().NodeMetricses().List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	result := make([]map[string]interface{}, 0)
	for _, nm := range nodeMetrics.Items {
		result = append(result, map[string]interface{}{
			"name":      nm.Name,
			"timestamp": nm.Timestamp.Time,
			"usage": map[string]interface{}{
				"cpu":    nm.Usage.Cpu().MilliValue(),
				"memory": nm.Usage.Memory().Value(),
			},
		})
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// GetPodMetrics 获取 Pod 监控指标
func GetPodMetrics(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	if config.MetricsClient == nil {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "Metrics server not available"))
		return
	}

	podMetrics, err := config.MetricsClient.MetricsV1beta1().PodMetricses(namespace).List(c, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	result := make([]map[string]interface{}, 0)
	for _, pm := range podMetrics.Items {
		containers := make([]map[string]interface{}, 0)
		for _, container := range pm.Containers {
			containers = append(containers, map[string]interface{}{
				"name": container.Name,
				"usage": map[string]interface{}{
					"cpu":    container.Usage.Cpu().MilliValue(),
					"memory": container.Usage.Memory().Value(),
				},
			})
		}

		result = append(result, map[string]interface{}{
			"name":       pm.Name,
			"namespace":  pm.Namespace,
			"timestamp":  pm.Timestamp.Time,
			"containers": containers,
		})
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// ListAlerts 列出告警规则
func ListAlerts(c *gin.Context) {
	alertsMutex.RLock()
	defer alertsMutex.RUnlock()

	alertList := make([]*model.Alert, 0, len(alerts))
	for _, alert := range alerts {
		alertList = append(alertList, alert)
	}

	c.JSON(http.StatusOK, model.SuccessResponse(alertList))
}

// GetAlert 获取单个告警规则
func GetAlert(c *gin.Context) {
	id := c.Param("id")

	alertsMutex.RLock()
	alert, exists := alerts[id]
	alertsMutex.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "Alert not found"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(alert))
}

// CreateAlert 创建告警规则
func CreateAlert(c *gin.Context) {
	var req model.CreateAlertRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	alert := &model.Alert{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Namespace:   req.Namespace,
		Type:        req.Type,
		Metric:      req.Metric,
		Operator:    req.Operator,
		Threshold:   req.Threshold,
		Duration:    req.Duration,
		Severity:    req.Severity,
		Enabled:     true,
		Labels:      req.Labels,
		Annotations: req.Annotations,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	alertsMutex.Lock()
	alerts[alert.ID] = alert
	alertsMutex.Unlock()

	// 持久化到文件（简单实现）
	saveAlertsToFile()

	c.JSON(http.StatusCreated, model.SuccessResponse(alert))
}

// UpdateAlert 更新告警规则
func UpdateAlert(c *gin.Context) {
	id := c.Param("id")

	alertsMutex.Lock()
	defer alertsMutex.Unlock()

	alert, exists := alerts[id]
	if !exists {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "Alert not found"))
		return
	}

	var req model.CreateAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	alert.Name = req.Name
	alert.Namespace = req.Namespace
	alert.Type = req.Type
	alert.Metric = req.Metric
	alert.Operator = req.Operator
	alert.Threshold = req.Threshold
	alert.Duration = req.Duration
	alert.Severity = req.Severity
	alert.Labels = req.Labels
	alert.Annotations = req.Annotations
	alert.UpdatedAt = time.Now()

	saveAlertsToFile()

	c.JSON(http.StatusOK, model.SuccessResponse(alert))
}

// DeleteAlert 删除告警规则
func DeleteAlert(c *gin.Context) {
	id := c.Param("id")

	alertsMutex.Lock()
	defer alertsMutex.Unlock()

	if _, exists := alerts[id]; !exists {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "Alert not found"))
		return
	}

	delete(alerts, id)
	saveAlertsToFile()

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{"message": "Alert deleted successfully"}))
}

// GetAlertHistory 获取告警历史
func GetAlertHistory(c *gin.Context) {
	historyMutex.RLock()
	defer historyMutex.RUnlock()

	// 可以添加过滤条件
	severity := c.Query("severity")
	status := c.Query("status")

	filtered := make([]*model.AlertHistory, 0)
	for _, h := range alertHistory {
		if severity != "" && h.Severity != severity {
			continue
		}
		if status != "" && h.Status != status {
			continue
		}
		filtered = append(filtered, h)
	}

	c.JSON(http.StatusOK, model.SuccessResponse(filtered))
}

// 保存告警规则到文件
func saveAlertsToFile() {
	data, err := json.MarshalIndent(alerts, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile("data/alerts.json", data, 0644)
}

// 从文件加载告警规则
func LoadAlertsFromFile() {
	data, err := os.ReadFile("data/alerts.json")
	if err != nil {
		return
	}

	alertsMutex.Lock()
	defer alertsMutex.Unlock()

	json.Unmarshal(data, &alerts)
}

func init() {
	// 创建数据目录
	os.MkdirAll("data", 0755)
	LoadAlertsFromFile()
}
