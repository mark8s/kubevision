package router

import (
	"kubevision/backend/api/handler"
	"kubevision/backend/api/middleware"
	"kubevision/backend/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, model.SuccessResponse(map[string]string{
			"status": "ok",
		}))
	})

	// API v1 路由组
	v1 := r.Group("/api/v1")
	// 应用 K8s 连接检查中间件
	v1.Use(middleware.K8sConnectionCheck())
	{
		// 集群信息
		v1.GET("/cluster/info", handler.GetClusterInfo)
		v1.GET("/cluster/version", handler.GetClusterVersion)

		// 命名空间
		namespaces := v1.Group("/namespaces")
		{
			namespaces.GET("", handler.ListNamespaces)
			namespaces.GET("/:name", handler.GetNamespace)
			namespaces.POST("", handler.CreateNamespace)
			namespaces.DELETE("/:name", handler.DeleteNamespace)
			namespaces.GET("/:name/events", handler.ListEvents) // Events for namespace
		}

		// Pods
		pods := v1.Group("/pods")
		{
			pods.GET("", handler.ListPods)
			pods.GET("/:namespace/:name", handler.GetPod)
			pods.GET("/:namespace/:name/detail", handler.GetPodDetail)
			pods.GET("/:namespace/:name/events", handler.GetPodEvents)
			pods.GET("/:namespace/:name/logs", handler.GetPodLogs)
			pods.GET("/:namespace/:name/logs/stream", handler.StreamPodLogs) // WebSocket 实时日志
			pods.GET("/:namespace/:name/containers", handler.GetPodContainers)
			pods.DELETE("/:namespace/:name", handler.DeletePod)
		}

		// Deployments
		deployments := v1.Group("/deployments")
		{
			deployments.GET("", handler.ListDeployments)
			deployments.GET("/:namespace/:name", handler.GetDeployment)
			deployments.POST("", handler.CreateDeployment)
			deployments.PUT("/:namespace/:name", handler.UpdateDeployment)
			deployments.DELETE("/:namespace/:name", handler.DeleteDeployment)
			deployments.PUT("/:namespace/:name/scale", handler.ScaleDeployment)
			deployments.POST("/:namespace/:name/restart", handler.RestartDeployment)
		}

		// Services
		services := v1.Group("/services")
		{
			services.GET("", handler.ListServices)
			services.GET("/:namespace/:name", handler.GetService)
			services.POST("", handler.CreateService)
			services.PUT("/:namespace/:name", handler.UpdateService)
			services.DELETE("/:namespace/:name", handler.DeleteService)
		}

		// ConfigMaps
		configmaps := v1.Group("/configmaps")
		{
			configmaps.GET("", handler.ListConfigMaps)
			configmaps.GET("/:namespace/:name", handler.GetConfigMap)
			configmaps.POST("", handler.CreateConfigMap)
			configmaps.PUT("/:namespace/:name", handler.UpdateConfigMap)
			configmaps.DELETE("/:namespace/:name", handler.DeleteConfigMap)
		}

		// Secrets
		secrets := v1.Group("/secrets")
		{
			secrets.GET("", handler.ListSecrets)
			secrets.GET("/:namespace/:name", handler.GetSecret)
			secrets.POST("", handler.CreateSecret)
			secrets.PUT("/:namespace/:name", handler.UpdateSecret)
			secrets.DELETE("/:namespace/:name", handler.DeleteSecret)
		}

		// Nodes
		nodes := v1.Group("/nodes")
		{
			nodes.GET("", handler.ListNodes)
			nodes.GET("/:name", handler.GetNode)
		}

		// StatefulSets
		statefulsets := v1.Group("/statefulsets")
		{
			statefulsets.GET("", handler.ListStatefulSets)
			statefulsets.GET("/:namespace/:name", handler.GetStatefulSet)
			statefulsets.POST("", handler.CreateStatefulSet)
			statefulsets.PUT("/:namespace/:name", handler.UpdateStatefulSet)
			statefulsets.DELETE("/:namespace/:name", handler.DeleteStatefulSet)
		}

		// DaemonSets
		daemonsets := v1.Group("/daemonsets")
		{
			daemonsets.GET("", handler.ListDaemonSets)
			daemonsets.GET("/:namespace/:name", handler.GetDaemonSet)
		}

		// 统计面板
		dashboard := v1.Group("/dashboard")
		{
			dashboard.GET("/overview", handler.GetDashboardOverview)
			dashboard.GET("/resource-usage", handler.GetResourceUsage)
			dashboard.GET("/pod-status", handler.GetPodStatus)
			dashboard.GET("/namespace-resources", handler.GetNamespaceResources)
		}

		// 监控告警
		monitoring := v1.Group("/monitoring")
		{
			monitoring.GET("/metrics/nodes", handler.GetNodeMetrics)
			monitoring.GET("/metrics/pods", handler.GetPodMetrics)

			// 告警规则
			monitoring.GET("/alerts", handler.ListAlerts)
			monitoring.GET("/alerts/:id", handler.GetAlert)
			monitoring.POST("/alerts", handler.CreateAlert)
			monitoring.PUT("/alerts/:id", handler.UpdateAlert)
			monitoring.DELETE("/alerts/:id", handler.DeleteAlert)

			// 告警历史
			monitoring.GET("/alert-history", handler.GetAlertHistory)
		}

		// 应用商店
		appstore := v1.Group("/appstore")
		{
			// Helm 仓库
			appstore.GET("/repos", handler.ListHelmRepos)
			appstore.POST("/repos", handler.AddHelmRepo)
			appstore.DELETE("/repos/:name", handler.DeleteHelmRepo)
			appstore.POST("/repos/update", handler.UpdateHelmRepos)

			// Charts
			appstore.GET("/charts", handler.ListCharts)
			appstore.GET("/charts/:repo/:name", handler.GetChartDetail)
			appstore.GET("/charts/:repo/:name/versions", handler.GetChartVersions)

			// 应用部署
			appstore.GET("/releases", handler.ListReleases)
			appstore.GET("/releases/:namespace/:name", handler.GetRelease)
			appstore.POST("/releases", handler.InstallRelease)
			appstore.PUT("/releases/:namespace/:name", handler.UpgradeRelease)
			appstore.DELETE("/releases/:namespace/:name", handler.UninstallRelease)
			appstore.POST("/releases/:namespace/:name/rollback", handler.RollbackRelease)
		}
	}
}
