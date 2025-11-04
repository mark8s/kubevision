package service

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kubevision/backend/config"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/repo"
)

var (
	settings *cli.EnvSettings
)

func init() {
	settings = cli.New()
}

// HelmService Helm 服务
type HelmService struct{}

// GetActionConfig 获取 Helm action 配置
func (s *HelmService) GetActionConfig(namespace string) (*action.Configuration, error) {
	actionConfig := new(action.Configuration)

	if config.RestConfig == nil {
		return nil, fmt.Errorf("Kubernetes 配置未初始化")
	}

	if err := actionConfig.Init(settings.RESTClientGetter(), namespace, "secret", log.Printf); err != nil {
		return nil, err
	}

	return actionConfig, nil
}

// ListRepos 列出仓库
func (s *HelmService) ListRepos() ([]*repo.Entry, error) {
	repoFile := settings.RepositoryConfig

	f, err := repo.LoadFile(repoFile)
	if err != nil {
		// 如果文件不存在，返回空列表
		return []*repo.Entry{}, nil
	}

	return f.Repositories, nil
}

// AddRepo 添加仓库
func (s *HelmService) AddRepo(name, url string) error {
	repoFile := settings.RepositoryConfig

	// 加载现有仓库
	f, err := repo.LoadFile(repoFile)
	if err != nil {
		f = repo.NewFile()
	}

	// 检查仓库是否已存在
	for _, r := range f.Repositories {
		if r.Name == name {
			return fmt.Errorf("仓库 %s 已存在", name)
		}
	}

	// 创建新仓库条目
	entry := &repo.Entry{
		Name: name,
		URL:  url,
	}

	// 创建 chart 仓库
	r, err := repo.NewChartRepository(entry, getter.All(settings))
	if err != nil {
		return err
	}

	// 下载索引文件
	if _, err := r.DownloadIndexFile(); err != nil {
		return fmt.Errorf("下载索引文件失败: %v", err)
	}

	// 添加到配置
	f.Update(entry)

	// 保存配置
	if err := f.WriteFile(repoFile, 0644); err != nil {
		return err
	}

	return nil
}

// RemoveRepo 删除仓库
func (s *HelmService) RemoveRepo(name string) error {
	repoFile := settings.RepositoryConfig

	f, err := repo.LoadFile(repoFile)
	if err != nil {
		return err
	}

	if !f.Remove(name) {
		return fmt.Errorf("仓库 %s 不存在", name)
	}

	return f.WriteFile(repoFile, 0644)
}

// UpdateRepos 更新所有仓库
func (s *HelmService) UpdateRepos() error {
	repoFile := settings.RepositoryConfig

	f, err := repo.LoadFile(repoFile)
	if err != nil {
		return err
	}

	for _, cfg := range f.Repositories {
		r, err := repo.NewChartRepository(cfg, getter.All(settings))
		if err != nil {
			log.Printf("更新仓库 %s 失败: %v", cfg.Name, err)
			continue
		}

		if _, err := r.DownloadIndexFile(); err != nil {
			log.Printf("下载索引文件失败 %s: %v", cfg.Name, err)
		}
	}

	return nil
}

// SearchCharts 搜索 Charts
func (s *HelmService) SearchCharts(keyword string) ([]map[string]interface{}, error) {
	// 使用缓存
	cache := GetCacheService()
	cacheKey := "helm_charts_" + keyword

	if cached, ok := cache.Get(cacheKey); ok {
		log.Printf("从缓存返回搜索结果 '%s'", keyword)
		return cached.([]map[string]interface{}), nil
	}

	repoFile := settings.RepositoryConfig

	f, err := repo.LoadFile(repoFile)
	if err != nil {
		log.Printf("加载仓库文件失败: %v", err)
		return []map[string]interface{}{}, nil
	}

	results := make([]map[string]interface{}, 0)

	for _, cfg := range f.Repositories {
		r, err := repo.NewChartRepository(cfg, getter.All(settings))
		if err != nil {
			log.Printf("创建仓库 %s 失败: %v", cfg.Name, err)
			continue
		}

		// 构建正确的索引文件路径：reponame-index.yaml
		indexFilePath := filepath.Join(r.CachePath, cfg.Name+"-index.yaml")

		indexFile, err := repo.LoadIndexFile(indexFilePath)
		if err != nil {
			log.Printf("加载索引文件失败 %s: %v", cfg.Name, err)
			continue
		}

		log.Printf("仓库 %s 包含 %d 个 chart", cfg.Name, len(indexFile.Entries))

		for name, versions := range indexFile.Entries {
			if keyword != "" && !containsKeyword(name, keyword) {
				continue
			}

			if len(versions) > 0 {
				latest := versions[0]
				results = append(results, map[string]interface{}{
					"name":        cfg.Name + "/" + name,
					"version":     latest.Version,
					"app_version": latest.AppVersion,
					"description": latest.Description,
					"icon":        latest.Icon,
				})
			}
		}
	}

	// 缓存结果 10 分钟
	cache.Set(cacheKey, results, 10*time.Minute)
	log.Printf("搜索 '%s' 找到 %d 个结果（已缓存）", keyword, len(results))

	return results, nil
}

// ListReleases 列出已安装的应用
func (s *HelmService) ListReleases(namespace string) ([]map[string]interface{}, error) {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return nil, err
	}

	client := action.NewList(actionConfig)
	if namespace == "" {
		client.AllNamespaces = true
	}

	releases, err := client.Run()
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0)
	for _, rel := range releases {
		results = append(results, map[string]interface{}{
			"name":        rel.Name,
			"namespace":   rel.Namespace,
			"revision":    rel.Version,
			"status":      rel.Info.Status.String(),
			"chart":       rel.Chart.Metadata.Name,
			"app_version": rel.Chart.Metadata.AppVersion,
			"updated":     rel.Info.LastDeployed.Time,
		})
	}

	return results, nil
}

// InstallRelease 安装应用
func (s *HelmService) InstallRelease(name, namespace, repoName, chartName, version string, values map[string]interface{}) error {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return err
	}

	// 从仓库索引中查找并下载 chart
	chartPath, err := s.downloadChartFromRepo(repoName, chartName, version)
	if err != nil {
		return fmt.Errorf("下载 chart 失败: %v", err)
	}
	log.Printf("Chart 已下载到: %s", chartPath)

	// 加载 chart
	chartRequested, err := loader.Load(chartPath)
	if err != nil {
		return fmt.Errorf("加载 chart 失败: %v", err)
	}

	// 安装
	client := action.NewInstall(actionConfig)
	client.ReleaseName = name
	client.Namespace = namespace
	client.CreateNamespace = true
	client.Timeout = 5 * time.Minute
	client.Wait = false

	// 使用 API 转换器作为 PostRenderer
	client.PostRenderer = NewAPIConvertRenderer()

	log.Printf("开始安装 %s 到 namespace: %s (启用 API 版本自动转换)", name, namespace)
	_, err = client.Run(chartRequested, values)
	if err != nil {
		return fmt.Errorf("安装失败: %v", err)
	}

	log.Printf("安装成功: %s", name)
	return nil
}

// UninstallRelease 卸载应用
func (s *HelmService) UninstallRelease(name, namespace string) error {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return err
	}

	client := action.NewUninstall(actionConfig)
	client.Timeout = 5 * time.Minute

	_, err = client.Run(name)
	return err
}

// GetRelease 获取应用详情
func (s *HelmService) GetRelease(name, namespace string) (map[string]interface{}, error) {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return nil, err
	}

	client := action.NewGet(actionConfig)
	release, err := client.Run(name)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"name":      release.Name,
		"namespace": release.Namespace,
		"version":   release.Version,
		"status":    release.Info.Status.String(),
		"chart":     release.Chart.Metadata.Name,
		"notes":     release.Info.Notes,
		"updated":   release.Info.LastDeployed.Time,
	}, nil
}

// downloadChartFromRepo 从仓库下载 chart
func (s *HelmService) downloadChartFromRepo(repoName, chartName, version string) (string, error) {
	repoFile := settings.RepositoryConfig
	f, err := repo.LoadFile(repoFile)
	if err != nil {
		return "", fmt.Errorf("加载仓库文件失败: %v", err)
	}

	// 找到对应的仓库配置
	var repoEntry *repo.Entry
	for _, cfg := range f.Repositories {
		if cfg.Name == repoName {
			repoEntry = cfg
			break
		}
	}
	if repoEntry == nil {
		return "", fmt.Errorf("仓库 %s 不存在", repoName)
	}

	// 创建仓库对象
	chartRepo, err := repo.NewChartRepository(repoEntry, getter.All(settings))
	if err != nil {
		return "", fmt.Errorf("创建仓库对象失败: %v", err)
	}

	// 加载索引文件
	indexFilePath := filepath.Join(chartRepo.CachePath, repoEntry.Name+"-index.yaml")
	indexFile, err := repo.LoadIndexFile(indexFilePath)
	if err != nil {
		return "", fmt.Errorf("加载索引文件失败: %v", err)
	}

	// 查找 chart
	chartVersions, ok := indexFile.Entries[chartName]
	if !ok || len(chartVersions) == 0 {
		return "", fmt.Errorf("chart %s 不存在", chartName)
	}

	// 选择版本
	var chartVersion *repo.ChartVersion
	if version == "" {
		// 使用最新版本
		chartVersion = chartVersions[0]
	} else {
		// 查找指定版本
		for _, cv := range chartVersions {
			if cv.Version == version {
				chartVersion = cv
				break
			}
		}
		if chartVersion == nil {
			return "", fmt.Errorf("版本 %s 不存在", version)
		}
	}

	// 下载 chart
	if len(chartVersion.URLs) == 0 {
		return "", fmt.Errorf("chart 没有可用的下载 URL")
	}

	chartURL := chartVersion.URLs[0]
	log.Printf("正在下载 chart: %s/%s (版本: %s)", repoName, chartName, chartVersion.Version)
	log.Printf("Chart URL: %s", chartURL)

	// 检查是否是 OCI registry
	if strings.HasPrefix(chartURL, "oci://") {
		log.Printf("检测到 OCI chart，使用 OCI 方式下载")
		return s.downloadOCIChart(chartURL, chartVersion.Version)
	}

	// 传统 HTTP chart
	fullURL := chartURL
	if !strings.HasPrefix(chartURL, "http") {
		fullURL = strings.TrimSuffix(repoEntry.URL, "/") + "/" + strings.TrimPrefix(chartURL, "/")
	}
	log.Printf("下载 URL: %s", fullURL)

	// 构造解压后的目录路径
	chartPath := filepath.Join(settings.RepositoryCache, chartName)

	// 检查是否已经下载并解压
	if _, err := os.Stat(chartPath); err == nil {
		log.Printf("Chart 已存在于缓存中: %s", chartPath)
		return chartPath, nil
	}

	// 清理可能存在的 .tgz 文件
	tgzPath := filepath.Join(settings.RepositoryCache, fmt.Sprintf("%s-%s.tgz", chartName, chartVersion.Version))
	os.Remove(tgzPath) // 忽略错误

	// 使用 action.Pull 下载
	pull := action.NewPullWithOpts(action.WithConfig(new(action.Configuration)))
	pull.Settings = settings
	pull.RepoURL = repoEntry.URL
	pull.Version = chartVersion.Version
	pull.DestDir = settings.RepositoryCache
	pull.Untar = true

	_, err = pull.Run(chartName)
	if err != nil {
		return "", fmt.Errorf("下载失败: %v", err)
	}

	log.Printf("Chart 下载成功，路径: %s", chartPath)
	return chartPath, nil
}

// downloadOCIChart 下载 OCI chart
func (s *HelmService) downloadOCIChart(ociURL, version string) (string, error) {
	// 去掉 URL 中的版本号（如果有的话）
	// oci://registry-1.docker.io/bitnamicharts/nginx:22.2.3 -> oci://registry-1.docker.io/bitnamicharts/nginx
	baseURL := ociURL
	if idx := strings.LastIndex(ociURL, ":"); idx > strings.LastIndex(ociURL, "/") {
		baseURL = ociURL[:idx]
		// 如果 URL 中包含版本，使用 URL 中的版本
		urlVersion := ociURL[idx+1:]
		if urlVersion != "" {
			version = urlVersion
		}
	}

	log.Printf("从 OCI registry 下载: %s (版本: %s)", baseURL, version)

	// 检查是否是 Docker Hub
	if strings.Contains(baseURL, "registry-1.docker.io") {
		log.Printf("⚠️  警告: 正在从 Docker Hub 下载，国内网络可能较慢")
		log.Printf("💡 建议: 使用阿里云等国内 Helm 仓库以获得更好的体验")
	}

	// 从 OCI URL 中提取 chart 名称
	// oci://registry-1.docker.io/bitnamicharts/nginx -> nginx
	parts := strings.Split(baseURL, "/")
	chartNameOnly := parts[len(parts)-1]

	// 构造解压后的目录路径
	chartPath := filepath.Join(settings.RepositoryCache, chartNameOnly)

	// 检查是否已经下载并解压
	if _, statErr := os.Stat(chartPath); statErr == nil {
		log.Printf("OCI Chart 已存在于缓存中: %s", chartPath)
		return chartPath, nil
	}

	// 清理可能存在的 .tgz 文件
	tgzPath := filepath.Join(settings.RepositoryCache, fmt.Sprintf("%s-%s.tgz", chartNameOnly, version))
	os.Remove(tgzPath) // 忽略错误

	// 使用 action.Pull 下载 OCI chart
	pull := action.NewPullWithOpts(action.WithConfig(new(action.Configuration)))
	pull.Settings = settings
	pull.Version = version
	pull.DestDir = settings.RepositoryCache
	pull.Untar = true

	_, pullErr := pull.Run(baseURL)
	if pullErr != nil {
		if strings.Contains(pullErr.Error(), "timeout") || strings.Contains(pullErr.Error(), "i/o timeout") {
			return "", fmt.Errorf("网络超时: 无法访问 Docker Hub (registry-1.docker.io)。建议:\n1. 配置 HTTP 代理\n2. 使用国内 Helm 仓库（如阿里云）\n原始错误: %v", pullErr)
		}
		return "", fmt.Errorf("OCI 下载失败: %v", pullErr)
	}

	log.Printf("OCI Chart 下载成功，路径: %s", chartPath)
	return chartPath, nil
}

// GetChartDetail 获取 Chart 详情
func (s *HelmService) GetChartDetail(repoName, chartName string) (map[string]interface{}, error) {
	repoFile := settings.RepositoryConfig
	f, err := repo.LoadFile(repoFile)
	if err != nil {
		return nil, err
	}

	for _, cfg := range f.Repositories {
		if cfg.Name != repoName {
			continue
		}

		r, err := repo.NewChartRepository(cfg, getter.All(settings))
		if err != nil {
			continue
		}

		indexFilePath := filepath.Join(r.CachePath, cfg.Name+"-index.yaml")
		indexFile, err := repo.LoadIndexFile(indexFilePath)
		if err != nil {
			continue
		}

		if versions, ok := indexFile.Entries[chartName]; ok && len(versions) > 0 {
			latest := versions[0]
			return map[string]interface{}{
				"name":        chartName,
				"version":     latest.Version,
				"app_version": latest.AppVersion,
				"description": latest.Description,
				"home":        latest.Home,
				"sources":     latest.Sources,
				"keywords":    latest.Keywords,
				"maintainers": latest.Maintainers,
				"icon":        latest.Icon,
				"api_version": latest.APIVersion,
				"deprecated":  latest.Deprecated,
			}, nil
		}
	}

	return nil, fmt.Errorf("chart not found")
}

// GetChartVersions 获取 Chart 所有版本
func (s *HelmService) GetChartVersions(repoName, chartName string) ([]map[string]interface{}, error) {
	repoFile := settings.RepositoryConfig
	f, err := repo.LoadFile(repoFile)
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0)

	for _, cfg := range f.Repositories {
		if cfg.Name != repoName {
			continue
		}

		r, err := repo.NewChartRepository(cfg, getter.All(settings))
		if err != nil {
			continue
		}

		indexFilePath := filepath.Join(r.CachePath, cfg.Name+"-index.yaml")
		indexFile, err := repo.LoadIndexFile(indexFilePath)
		if err != nil {
			continue
		}

		if versions, ok := indexFile.Entries[chartName]; ok {
			for _, v := range versions {
				results = append(results, map[string]interface{}{
					"version":     v.Version,
					"app_version": v.AppVersion,
					"description": v.Description,
					"created":     v.Created,
				})
			}
		}
	}

	return results, nil
}

// UpgradeRelease 升级应用
func (s *HelmService) UpgradeRelease(name, namespace, repoName, chartName, version string, values map[string]interface{}) error {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return err
	}

	// 从仓库索引中查找并下载 chart
	chartPath, err := s.downloadChartFromRepo(repoName, chartName, version)
	if err != nil {
		return fmt.Errorf("下载 chart 失败: %v", err)
	}

	// 加载 chart
	chartRequested, err := loader.Load(chartPath)
	if err != nil {
		return fmt.Errorf("加载 chart 失败: %v", err)
	}

	// 升级
	client := action.NewUpgrade(actionConfig)
	client.Namespace = namespace
	client.Timeout = 5 * time.Minute
	client.Wait = false

	// 使用 API 转换器作为 PostRenderer
	client.PostRenderer = NewAPIConvertRenderer()

	log.Printf("开始升级 %s (启用 API 版本自动转换)", name)
	_, err = client.Run(name, chartRequested, values)
	return err
}

// RollbackRelease 回滚应用
func (s *HelmService) RollbackRelease(name, namespace string, revision int) error {
	actionConfig, err := s.GetActionConfig(namespace)
	if err != nil {
		return err
	}

	client := action.NewRollback(actionConfig)
	client.Version = revision
	client.Timeout = 5 * time.Minute
	client.Wait = false

	return client.Run(name)
}

func containsKeyword(s, keyword string) bool {
	// 简单的包含判断，不区分大小写
	s = strings.ToLower(s)
	keyword = strings.ToLower(keyword)
	return strings.Contains(s, keyword)
}

// NewHelmService 创建 Helm 服务实例
func NewHelmService() *HelmService {
	return &HelmService{}
}
