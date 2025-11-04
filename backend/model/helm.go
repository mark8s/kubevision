package model

import "time"

// HelmRepo Helm 仓库
type HelmRepo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// AddRepoRequest 添加仓库请求
type AddRepoRequest struct {
	Name string `json:"name" binding:"required"`
	URL  string `json:"url" binding:"required"`
}

// Chart 应用图表
type Chart struct {
	Name        string   `json:"name"`
	Repo        string   `json:"repo"`
	Version     string   `json:"version"`
	AppVersion  string   `json:"app_version"`
	Description string   `json:"description"`
	Icon        string   `json:"icon,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
}

// ChartVersion Chart 版本信息
type ChartVersion struct {
	Version    string    `json:"version"`
	AppVersion string    `json:"app_version"`
	Created    time.Time `json:"created"`
	Deprecated bool      `json:"deprecated"`
	Digest     string    `json:"digest"`
}

// Release 应用发布
type Release struct {
	Name         string    `json:"name"`
	Namespace    string    `json:"namespace"`
	Revision     int       `json:"revision"`
	Status       string    `json:"status"`
	Chart        string    `json:"chart"`
	ChartVersion string    `json:"chart_version"`
	AppVersion   string    `json:"app_version"`
	Updated      time.Time `json:"updated"`
	Description  string    `json:"description,omitempty"`
}

// InstallReleaseRequest 安装应用请求
type InstallReleaseRequest struct {
	Name            string                 `json:"name" binding:"required"`
	Namespace       string                 `json:"namespace" binding:"required"`
	Repo            string                 `json:"repo" binding:"required"`
	Chart           string                 `json:"chart" binding:"required"`
	Version         string                 `json:"version"`
	Values          map[string]interface{} `json:"values,omitempty"`
	CreateNamespace bool                   `json:"create_namespace"`
}

// UpgradeReleaseRequest 升级应用请求
type UpgradeReleaseRequest struct {
	Repo    string                 `json:"repo" binding:"required"`
	Chart   string                 `json:"chart" binding:"required"`
	Version string                 `json:"version"`
	Values  map[string]interface{} `json:"values,omitempty"`
}

// RollbackReleaseRequest 回滚应用请求
type RollbackReleaseRequest struct {
	Revision int `json:"revision" binding:"required"`
}
