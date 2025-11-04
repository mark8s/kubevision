package handler

import (
	"log"
	"net/http"

	"kubevision/backend/model"
	"kubevision/backend/service"

	"github.com/gin-gonic/gin"
)

var helmService = service.NewHelmService()

// ListHelmRepos 列出 Helm 仓库
func ListHelmRepos(c *gin.Context) {
	repos, err := helmService.ListRepos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	result := make([]model.HelmRepo, 0)
	for _, repo := range repos {
		result = append(result, model.HelmRepo{
			Name: repo.Name,
			URL:  repo.URL,
		})
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// AddHelmRepo 添加 Helm 仓库
func AddHelmRepo(c *gin.Context) {
	var req model.AddRepoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	if err := helmService.AddRepo(req.Name, req.URL); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "添加仓库失败: "+err.Error()))
		return
	}

	// 清除缓存，因为仓库列表变更了
	service.GetCacheService().Clear()

	c.JSON(http.StatusCreated, model.SuccessResponse(map[string]string{
		"message": "Helm 仓库添加成功",
	}))
}

// DeleteHelmRepo 删除 Helm 仓库
func DeleteHelmRepo(c *gin.Context) {
	name := c.Param("name")

	if err := helmService.RemoveRepo(name); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "删除仓库失败: "+err.Error()))
		return
	}

	// 清除缓存，因为仓库列表变更了
	service.GetCacheService().Clear()

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
		"message": "Helm 仓库删除成功",
	}))
}

// UpdateHelmRepos 更新 Helm 仓库
func UpdateHelmRepos(c *gin.Context) {
	if err := helmService.UpdateRepos(); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "更新仓库失败: "+err.Error()))
		return
	}

	// 清除缓存，因为仓库内容更新了
	service.GetCacheService().Clear()

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
		"message": "Helm 仓库更新成功",
	}))
}

// ListCharts 列出可用的 Charts
func ListCharts(c *gin.Context) {
	keyword := c.Query("keyword")

	charts, err := helmService.SearchCharts(keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(charts))
}

// GetChartDetail 获取 Chart 详情
func GetChartDetail(c *gin.Context) {
	repo := c.Param("repo")
	name := c.Param("name")

	detail, err := helmService.GetChartDetail(repo, name)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "Chart 未找到: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(detail))
}

// GetChartVersions 获取 Chart 版本列表
func GetChartVersions(c *gin.Context) {
	repo := c.Param("repo")
	name := c.Param("name")

	versions, err := helmService.GetChartVersions(repo, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "获取版本列表失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(versions))
}

// ListReleases 列出已安装的应用
func ListReleases(c *gin.Context) {
	namespace := c.DefaultQuery("namespace", "")

	releases, err := helmService.ListReleases(namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(releases))
}

// GetRelease 获取应用详情
func GetRelease(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	release, err := helmService.GetRelease(name, namespace)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "Release not found: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(release))
}

// InstallRelease 安装应用
func InstallRelease(c *gin.Context) {
	var req model.InstallReleaseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	log.Printf("准备安装 chart: %s/%s (版本: %s) 到 namespace: %s", req.Repo, req.Chart, req.Version, req.Namespace)

	// 直接安装，不需要单独拉取
	if err := helmService.InstallRelease(req.Name, req.Namespace, req.Repo, req.Chart, req.Version, req.Values); err != nil {
		log.Printf("安装失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "安装失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(map[string]string{
		"message": "应用安装成功",
		"name":    req.Name,
	}))
}

// UpgradeRelease 升级应用
func UpgradeRelease(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var req model.UpgradeReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	log.Printf("准备升级 release: %s, chart: %s/%s (版本: %s)", name, req.Repo, req.Chart, req.Version)

	// 升级 release
	if err := helmService.UpgradeRelease(name, namespace, req.Repo, req.Chart, req.Version, req.Values); err != nil {
		log.Printf("升级失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "升级失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
		"message": "应用升级成功",
		"name":    name,
	}))
}

// UninstallRelease 卸载应用
func UninstallRelease(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	if err := helmService.UninstallRelease(name, namespace); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "卸载失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
		"message": "应用卸载成功",
	}))
}

// RollbackRelease 回滚应用
func RollbackRelease(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	var req model.RollbackReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	log.Printf("正在回滚 release: %s (命名空间: %s, 版本: %d)", name, namespace, req.Revision)
	if err := helmService.RollbackRelease(name, namespace, req.Revision); err != nil {
		log.Printf("回滚失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "回滚失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
		"message": "应用回滚成功",
		"name":    name,
	}))
}
