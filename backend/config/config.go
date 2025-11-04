package config

import (
	"log"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/metrics/pkg/client/clientset/versioned"
)

var (
	K8sClient     *kubernetes.Clientset
	MetricsClient *versioned.Clientset
	RestConfig    *rest.Config
)

// InitConfig 初始化配置
func InitConfig() error {
	log.Println("Initializing configuration...")
	return nil
}

// InitK8sClient 初始化 Kubernetes 客户端
func InitK8sClient() error {
	var err error
	var config *rest.Config

	// 尝试使用 in-cluster 配置
	config, err = rest.InClusterConfig()
	if err != nil {
		// 如果不在集群内，使用 kubeconfig
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				log.Printf("Warning: Failed to get home directory: %v", err)
				return err
			}
			kubeconfig = filepath.Join(home, ".kube", "config")
		}

		log.Printf("Attempting to load kubeconfig from: %s", kubeconfig)

		// 检查文件是否存在
		if _, err := os.Stat(kubeconfig); os.IsNotExist(err) {
			log.Printf("Warning: kubeconfig file not found at %s", kubeconfig)
			log.Println("Please ensure you have a valid kubeconfig file or access to a Kubernetes cluster")
			return err
		}

		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			log.Printf("Warning: Failed to build config from kubeconfig: %v", err)
			return err
		}
	}

	// 开发环境：跳过 TLS 验证（生产环境请勿使用）
	if os.Getenv("K8S_INSECURE_SKIP_TLS_VERIFY") == "true" {
		log.Println("⚠️  Warning: Skipping TLS verification (insecure mode)")
		config.TLSClientConfig.Insecure = true
		config.TLSClientConfig.CAData = nil
		config.TLSClientConfig.CAFile = ""
	}

	RestConfig = config

	// 创建 Kubernetes 客户端
	K8sClient, err = kubernetes.NewForConfig(config)
	if err != nil {
		log.Printf("Warning: Failed to create K8s client: %v", err)
		return err
	}

	// 测试连接
	_, err = K8sClient.ServerVersion()
	if err != nil {
		log.Printf("Warning: Cannot connect to Kubernetes cluster: %v", err)
		log.Println("Please check your cluster connection and kubeconfig file")
		return err
	}

	// 创建 Metrics 客户端
	MetricsClient, err = versioned.NewForConfig(config)
	if err != nil {
		log.Printf("Warning: Failed to create metrics client: %v", err)
		log.Println("Metrics features will be disabled")
	}

	log.Println("K8s client initialized successfully")
	return nil
}
