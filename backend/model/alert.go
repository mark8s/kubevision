package model

import "time"

// Alert 告警规则
type Alert struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace,omitempty"`
	Type        string            `json:"type"`     // node, pod, deployment, etc.
	Metric      string            `json:"metric"`   // cpu, memory, disk, etc.
	Operator    string            `json:"operator"` // >, <, >=, <=, ==
	Threshold   float64           `json:"threshold"`
	Duration    int               `json:"duration"` // 持续时间（秒）
	Severity    string            `json:"severity"` // info, warning, critical
	Enabled     bool              `json:"enabled"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// AlertHistory 告警历史
type AlertHistory struct {
	ID           string            `json:"id"`
	AlertID      string            `json:"alert_id"`
	AlertName    string            `json:"alert_name"`
	ResourceName string            `json:"resource_name"`
	Namespace    string            `json:"namespace,omitempty"`
	Severity     string            `json:"severity"`
	Message      string            `json:"message"`
	Value        float64           `json:"value"`
	Status       string            `json:"status"` // firing, resolved
	StartsAt     time.Time         `json:"starts_at"`
	EndsAt       *time.Time        `json:"ends_at,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
}

// CreateAlertRequest 创建告警请求
type CreateAlertRequest struct {
	Name        string            `json:"name" binding:"required"`
	Namespace   string            `json:"namespace"`
	Type        string            `json:"type" binding:"required"`
	Metric      string            `json:"metric" binding:"required"`
	Operator    string            `json:"operator" binding:"required"`
	Threshold   float64           `json:"threshold" binding:"required"`
	Duration    int               `json:"duration"`
	Severity    string            `json:"severity" binding:"required"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}
