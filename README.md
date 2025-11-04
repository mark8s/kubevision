# KubeVision - Kubernetes 可视化管理平台

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21-blue" alt="Go">
  <img src="https://img.shields.io/badge/Vue-3.3-green" alt="Vue">
  <img src="https://img.shields.io/badge/Kubernetes-1.28-326CE5" alt="Kubernetes">
  <img src="https://img.shields.io/badge/License-MIT-yellow" alt="License">
</p>

一个现代化的 Kubernetes 可视化管理平台，提供完整的集群资源管理、监控告警和应用商店功能。

## ✨ 特性

### 🎯 核心功能
- **资源管理** - 完整支持 K8s 核心资源的 CRUD 操作
  - Pods、Deployments、StatefulSets、DaemonSets
  - Services、ConfigMaps、Secrets
  - Nodes、Namespaces
  - Pod 日志查看
  - Deployment 扩缩容

### 📊 统计面板
- 集群资源概览统计
- Pod 状态分布可视化
- 节点资源使用情况
- 命名空间资源统计
- 实时数据刷新

### 🔔 监控告警
- 自定义告警规则
  - 支持多种资源类型（Node、Pod、Deployment）
  - 支持多种监控指标（CPU、Memory、Disk）
  - 灵活的告警条件配置
  - 多级严重程度（Info、Warning、Critical）
- 告警历史记录
- 节点和 Pod 实时监控指标（需要 metrics-server）

### 🛒 应用商店
- Helm Chart 管理
  - 应用搜索和浏览
  - 一键安装应用
  - 应用升级和回滚
  - 应用卸载
- Helm 仓库管理
  - 添加/删除仓库
  - 仓库更新
  - 多仓库支持
- 已安装应用管理

## 🏗️ 技术栈

### 后端
- **Go 1.21** - 高性能服务端语言
- **Gin** - Web 框架
- **client-go** - Kubernetes 官方客户端
- **Helm SDK** - 应用商店功能

### 前端
- **Vue 3** - 渐进式 JavaScript 框架
- **TypeScript** - 类型安全
- **Element Plus** - UI 组件库
- **Vue Router** - 路由管理
- **Pinia** - 状态管理
- **ECharts** - 数据可视化
- **Vite** - 构建工具

## 📦 快速开始

### 前置要求

- Go 1.21+
- Node.js 18+
- Kubernetes 集群访问权限（kubeconfig）
- （可选）Helm 3.x - 用于应用商店功能
- （可选）metrics-server - 用于监控功能

### 后端启动

```bash
# 安装依赖
cd backend
go mod download

# 运行后端服务
go run main.go
```

后端服务将在 `http://localhost:8000` 启动

### 前端启动

```bash
# 安装依赖
cd frontend
npm install

# 运行开发服务器
npm run dev
```

前端服务将在 `http://localhost:5173` 启动

### 配置

后端会自动尝试以下方式连接 Kubernetes：

1. **in-cluster 配置** - 如果在 K8s 集群内运行
2. **KUBECONFIG 环境变量** - 指定的 kubeconfig 文件路径
3. **默认位置** - `~/.kube/config`

## 📱 功能截图

### 仪表板
- 集群资源统计卡片
- Pod 状态分布饼图
- 节点资源使用柱状图
- 命名空间资源详细列表

### 工作负载管理
- Pods 列表和日志查看
- Deployments 管理和扩缩容
- StatefulSets 和 DaemonSets 管理

### 监控告警
- 告警规则配置
- 告警历史查询
- 实时监控指标展示

### 应用商店
- Helm Chart 浏览和搜索
- 应用一键安装
- 已安装应用管理
- Helm 仓库管理

## 🔧 API 文档

### 基础路径
```
http://localhost:8000/api/v1
```

### 主要端点

#### 集群信息
- `GET /cluster/info` - 获取集群信息
- `GET /cluster/version` - 获取集群版本

#### Pods
- `GET /pods?namespace={ns}` - 列出 Pods
- `GET /pods/{namespace}/{name}` - 获取 Pod 详情
- `DELETE /pods/{namespace}/{name}` - 删除 Pod
- `GET /pods/{namespace}/{name}/logs` - 获取 Pod 日志

#### Deployments
- `GET /deployments?namespace={ns}` - 列出 Deployments
- `GET /deployments/{namespace}/{name}` - 获取 Deployment 详情
- `POST /deployments` - 创建 Deployment
- `PUT /deployments/{namespace}/{name}` - 更新 Deployment
- `DELETE /deployments/{namespace}/{name}` - 删除 Deployment
- `PUT /deployments/{namespace}/{name}/scale` - 扩缩容

#### 监控告警
- `GET /monitoring/metrics/nodes` - 获取节点监控指标
- `GET /monitoring/metrics/pods` - 获取 Pod 监控指标
- `GET /monitoring/alerts` - 列出告警规则
- `POST /monitoring/alerts` - 创建告警规则
- `PUT /monitoring/alerts/{id}` - 更新告警规则
- `DELETE /monitoring/alerts/{id}` - 删除告警规则

#### 应用商店
- `GET /appstore/repos` - 列出 Helm 仓库
- `POST /appstore/repos` - 添加 Helm 仓库
- `GET /appstore/charts` - 搜索 Charts
- `GET /appstore/releases` - 列出已安装应用
- `POST /appstore/releases` - 安装应用
- `DELETE /appstore/releases/{namespace}/{name}` - 卸载应用

## 🔐 安全建议

1. **生产环境部署**
   - 配置适当的 RBAC 权限
   - 使用 Service Account 而非 kubeconfig
   - 启用 TLS/SSL
   - 添加身份认证和授权

2. **网络安全**
   - 使用 Ingress 而非直接暴露服务
   - 配置网络策略
   - 限制 API 访问

3. **敏感数据**
   - Secrets 数据不应明文显示
   - 定期轮换凭证
   - 使用加密存储

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

## 🙏 致谢

- [Kubernetes](https://kubernetes.io/)
- [Vue.js](https://vuejs.org/)
- [Gin](https://gin-gonic.com/)
- [Element Plus](https://element-plus.org/)
- [Helm](https://helm.sh/)

## 📞 联系方式

- 项目地址：https://github.com/yourusername/kubevision
- 问题反馈：https://github.com/yourusername/kubevision/issues

---

⭐ 如果这个项目对你有帮助，请给个 Star！

