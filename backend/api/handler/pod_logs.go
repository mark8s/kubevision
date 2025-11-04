package handler

import (
	"bufio"
	"context"
	"io"
	"kubevision/backend/config"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域
	},
}

// StreamPodLogs 通过 WebSocket 流式传输 Pod 日志
func StreamPodLogs(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	container := c.DefaultQuery("container", "")
	tailLines := int64(100)

	// 升级为 WebSocket 连接
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 配置日志选项 - 确保 Follow 为 true
	podLogOpts := &corev1.PodLogOptions{
		Container: container,
		Follow:    true, // 强制设置为 true，实时跟踪
		TailLines: &tailLines,
	}

	// 创建日志流请求
	req := config.K8sClient.CoreV1().Pods(namespace).GetLogs(name, podLogOpts)

	// 创建可取消的 context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 打开日志流
	stream, err := req.Stream(ctx)
	if err != nil {
		log.Printf("打开日志流失败: %v", err)
		conn.WriteMessage(websocket.TextMessage, []byte("错误: "+err.Error()))
		return
	}
	defer stream.Close()

	// 启动协程处理客户端消息（用于关闭连接）
	go func() {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				log.Printf("客户端断开连接: %v", err)
				cancel() // 取消日志流
				return
			}
		}
	}()

	// 启动协程定期发送心跳，验证连接是否活跃
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 发送心跳消息到客户端（可选，用于调试）
				// heartbeat := fmt.Sprintf("\n[%s] ❤️ 连接活跃\n", time.Now().Format("15:04:05"))
				// conn.WriteMessage(websocket.TextMessage, []byte(heartbeat))
			}
		}
	}()

	// 读取并发送日志
	reader := bufio.NewReader(stream)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					conn.WriteMessage(websocket.TextMessage, []byte("\n[日志流结束]\n"))
					return
				}
				log.Printf("读取日志失败: %v", err)
				return
			}

			// 立即发送日志行到客户端（无延迟）
			if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
				return
			}
		}
	}
}

// GetPodContainers 获取 Pod 的所有容器名称
func GetPodContainers(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	pod, err := config.K8sClient.CoreV1().Pods(namespace).Get(c, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	containers := make([]string, 0)
	for _, container := range pod.Spec.Containers {
		containers = append(containers, container.Name)
	}

	c.JSON(http.StatusOK, gin.H{"containers": containers})
}
