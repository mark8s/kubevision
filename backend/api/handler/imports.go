package handler

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// 这个文件用于统一管理 handler 包的导入
// 避免在每个文件中重复导入 metav1
var _ = metav1.ListOptions{}
