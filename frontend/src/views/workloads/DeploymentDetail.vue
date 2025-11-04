<template>
  <div class="deployment-detail-container">
    <el-page-header @back="goBack" title="返回">
      <template #content>
        <span class="text-large font-600 mr-3">{{ deployment?.metadata?.name || name }}</span>
      </template>
      <template #extra>
        <el-dropdown trigger="click">
          <el-button type="primary">
            更多操作 <el-icon class="el-icon--right"><arrow-down /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="showLogs">
                <el-icon><Document /></el-icon> 日志
              </el-dropdown-item>
              <el-dropdown-item @click="activeTab = 'yaml'">
                <el-icon><Document /></el-icon> 查看 YAML
              </el-dropdown-item>
              <el-dropdown-item @click="downloadYaml">
                <el-icon><Download /></el-icon> YAML 下载
              </el-dropdown-item>
              <el-dropdown-item divided @click="showScaleDialog">
                <el-icon><Refresh /></el-icon> 副本
              </el-dropdown-item>
              <el-dropdown-item @click="restartDeployment">
                <el-icon><RefreshRight /></el-icon> 重启服务
              </el-dropdown-item>
              <el-dropdown-item divided @click="showEditDialog">
                <el-icon><Edit /></el-icon> 编辑
              </el-dropdown-item>
              <el-dropdown-item @click="handleDelete" style="color: #f56c6c">
                <el-icon><Delete /></el-icon> 删除
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
    </el-page-header>

    <!-- 顶部信息卡片 -->
    <el-card class="info-card" v-if="deployment && deployment.metadata">
      <el-row :gutter="20">
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">集群:</span>
            <span class="info-value">{{ deployment.metadata?.clusterName || 'default' }}</span>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">环境:</span>
            <span class="info-value">{{ deployment.metadata?.namespace || namespace }}</span>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">项目:</span>
            <span class="info-value">{{ deployment.metadata?.labels?.app || '增值服务' }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">镜像:</span>
            <span class="info-value image-text">{{ getMainImage() }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">状态:</span>
            <el-tag :type="getStatusType()" size="small" style="margin-left: 5px">
              {{ getStatusText() }}
            </el-tag>
          </div>
        </el-col>
      </el-row>
      <el-row :gutter="20" style="margin-top: 15px">
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">运行时间:</span>
            <span class="info-value">{{ getRunningTime() }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">内部访问地址:</span>
            <span class="info-value">{{ getInternalAccess() }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">外部访问地址:</span>
            <span class="info-value">{{ getExternalAccess() }}</span>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">版本号:</span>
            <span class="info-value">{{ deployment.metadata.labels?.version || deployment.metadata.resourceVersion }}</span>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="info-item">
            <span class="info-label">端口:</span>
            <span class="info-value">{{ getPorts() }}</span>
          </div>
        </el-col>
      </el-row>
      <el-row :gutter="20" style="margin-top: 15px">
        <el-col :span="24">
          <div class="info-item">
            <span class="info-label">创建时间:</span>
            <span class="info-value">{{ formatDate(deployment.metadata.creationTimestamp) }}</span>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 副本进度圆环 -->
    <div class="replica-progress" v-if="deployment && deployment.spec && deployment.status">
      <el-progress 
        type="circle" 
        :percentage="getReplicaPercentage()" 
        :width="120"
        :color="getReplicaPercentage() === 100 ? '#67c23a' : '#e6a23c'"
      >
        <template #default="{ percentage }">
          <span class="percentage-value">{{ deployment.status?.readyReplicas || 0 }}/{{ deployment.spec?.replicas || 0 }}</span>
          <div class="percentage-label">副本</div>
        </template>
      </el-progress>
      <div class="replica-info">
        <div class="replica-item">
          <span class="label">期望副本数:</span>
          <span class="value">{{ deployment.spec?.replicas || 0 }}</span>
        </div>
        <div class="replica-item">
          <span class="label">当前副本数:</span>
          <span class="value">{{ deployment.status?.replicas || 0 }}</span>
        </div>
      </div>
    </div>

    <!-- 主内容标签页 -->
    <el-card class="content-card" v-loading="loading">
      <el-tabs v-model="activeTab" v-if="deployment">
        <!-- 总览 -->
        <el-tab-pane label="总览" name="overview">
          <!-- 容器组 -->
          <div class="section">
            <div class="section-title">容器组</div>
            <el-button size="small" @click="loadPods" :icon="Refresh" style="margin-bottom: 10px">刷新</el-button>
            <el-table :data="pods" class="pods-table" v-loading="loadingPods">
              <el-table-column label="名称" min-width="200">
                <template #default="{ row }">
                  <el-link type="primary" @click="viewPodDetail(row)">
                    {{ row.metadata.name }}
                  </el-link>
                  <div class="pod-time">创建于 {{ formatDate(row.metadata.creationTimestamp) }}</div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="120">
                <template #default="{ row }">
                  <el-tag :type="getPodStatusType(row.status.phase)" size="small">
                    {{ getPodStatusText(row.status.phase) }} ({{ getRunningContainers(row) }}/{{ row.spec.containers.length }})
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column label="重启次数" width="100" align="center">
                <template #default="{ row }">
                  {{ getPodRestarts(row) }}
                </template>
              </el-table-column>
              <el-table-column label="CPU 使用率/使用量" width="180">
                <template #default="{ row }">
                  <div v-if="podMetrics[row.metadata.name]">
                    <el-progress :percentage="podMetrics[row.metadata.name].cpuPercent" :show-text="false" />
                    <span style="font-size: 12px; color: #909399">
                      {{ podMetrics[row.metadata.name].cpuUsage }}
                    </span>
                  </div>
                  <span v-else style="color: #909399">-</span>
                </template>
              </el-table-column>
              <el-table-column label="RSS 内存使用率/使用量" width="180">
                <template #default="{ row }">
                  <div v-if="podMetrics[row.metadata.name]">
                    <el-progress :percentage="podMetrics[row.metadata.name].memPercent" :show-text="false" />
                    <span style="font-size: 12px; color: #909399">
                      {{ podMetrics[row.metadata.name].memUsage }}
                    </span>
                  </div>
                  <span v-else style="color: #909399">-</span>
                </template>
              </el-table-column>
              <el-table-column label="节点" width="200">
                <template #default="{ row }">
                  {{ row.spec.nodeName }}
                  <div class="pod-time">{{ row.status.hostIP }}</div>
                </template>
              </el-table-column>
              <el-table-column label="容器组 IP 地址" width="150">
                <template #default="{ row }">
                  {{ row.status.podIP || '-' }}
                </template>
              </el-table-column>
              <el-table-column label="操作" width="100" fixed="right">
                <template #default="{ row }">
                  <el-dropdown trigger="click" size="small">
                    <el-button size="small" text>
                      <el-icon><MoreFilled /></el-icon>
                    </el-button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item @click="viewPodDetail(row)">详情</el-dropdown-item>
                        <el-dropdown-item @click="viewPodLogs(row)">日志</el-dropdown-item>
                        <el-dropdown-item @click="deletePod(row)" style="color: #f56c6c">删除</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </template>
              </el-table-column>
            </el-table>
          </div>

          <!-- 服务状态监控 -->
          <div class="section">
            <div class="section-title">服务状态监控</div>
            <el-row :gutter="20">
              <el-col :span="8">
                <div class="monitor-card">
                  <div class="monitor-value">{{ deployment.spec.replicas || 0 }}</div>
                  <div class="monitor-label">应用程序运行指标</div>
                </div>
              </el-col>
              <el-col :span="8">
                <div class="monitor-card">
                  <div class="monitor-value">100</div>
                  <div class="monitor-label">请求成功率（%）</div>
                </div>
              </el-col>
              <el-col :span="8">
                <div class="monitor-card">
                  <div class="monitor-value">{{ pods.length }}</div>
                  <div class="monitor-label">服务负载（calls / min）</div>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-tab-pane>

        <!-- 高级信息 -->
        <el-tab-pane label="高级信息" name="advanced">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="名称">{{ deployment.metadata.name }}</el-descriptions-item>
            <el-descriptions-item label="命名空间">{{ deployment.metadata.namespace }}</el-descriptions-item>
            <el-descriptions-item label="UID" span="2">
              <span style="font-family: monospace; font-size: 12px">{{ deployment.metadata.uid }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="策略">{{ deployment.spec.strategy?.type || 'RollingUpdate' }}</el-descriptions-item>
            <el-descriptions-item label="最小就绪时间">{{ deployment.spec.minReadySeconds || 0 }}s</el-descriptions-item>
            <el-descriptions-item label="滚动更新策略" span="2" v-if="deployment.spec.strategy?.rollingUpdate">
              MaxSurge: {{ deployment.spec.strategy.rollingUpdate.maxSurge }}, 
              MaxUnavailable: {{ deployment.spec.strategy.rollingUpdate.maxUnavailable }}
            </el-descriptions-item>
          </el-descriptions>

          <!-- 标签 -->
          <div style="margin-top: 30px">
            <h3>标签</h3>
            <el-divider style="margin: 10px 0" />
            <el-tag v-for="(value, key) in deployment.metadata.labels" :key="key" style="margin: 5px" size="large">
              {{ key }}: {{ value }}
            </el-tag>
          </div>

          <!-- Selector -->
          <div style="margin-top: 30px">
            <h3>Selector (选择器)</h3>
            <el-divider style="margin: 10px 0" />
            <el-tag v-for="(value, key) in deployment.spec.selector?.matchLabels" :key="key" style="margin: 5px" type="info" size="large">
              {{ key }}: {{ value }}
            </el-tag>
          </div>
        </el-tab-pane>

        <!-- 容器配置 -->
        <el-tab-pane label="容器配置" name="containers">
          <div v-for="(container, index) in deployment.spec.template.spec.containers" :key="index" class="container-card">
            <div class="container-header">
              <div class="container-left">
                <div class="container-icon">
                  <el-icon :size="28" color="#409EFF"><Box /></el-icon>
                </div>
                <div class="container-info">
                  <div class="container-name">{{ container.name }}</div>
                  <div class="container-image">{{ container.image }}</div>
                </div>
              </div>
              <div class="container-right">
                <div class="meta-item" v-if="container.ports && container.ports.length > 0">
                  <span class="meta-value">{{ container.ports.map(p => `${p.containerPort}/${p.protocol}`).join(', ') }}</span>
                  <span class="meta-label">端口</span>
                </div>
              </div>
            </div>

            <el-divider />

            <!-- 资源配置 -->
            <div v-if="container.resources">
              <h4>资源配置</h4>
              <el-descriptions :column="2" border size="small">
                <el-descriptions-item label="CPU 请求">
                  {{ container.resources.requests?.cpu || 'N/A' }}
                </el-descriptions-item>
                <el-descriptions-item label="CPU 限制">
                  {{ container.resources.limits?.cpu || 'N/A' }}
                </el-descriptions-item>
                <el-descriptions-item label="内存请求">
                  {{ container.resources.requests?.memory || 'N/A' }}
                </el-descriptions-item>
                <el-descriptions-item label="内存限制">
                  {{ container.resources.limits?.memory || 'N/A' }}
                </el-descriptions-item>
              </el-descriptions>
            </div>
          </div>
        </el-tab-pane>

        <!-- 环境变量 -->
        <el-tab-pane label="环境变量" name="env">
          <div v-for="(container, index) in deployment.spec.template.spec.containers" :key="index">
            <h3>{{ container.name }}</h3>
            <el-table :data="container.env || []" style="width: 100%; margin-bottom: 20px">
              <el-table-column prop="name" label="名称" width="300" />
              <el-table-column label="值" min-width="400">
                <template #default="{ row }">
                  <span v-if="row.value">{{ row.value }}</span>
                  <el-tag v-else-if="row.valueFrom" type="info" size="small">来自配置</el-tag>
                  <span v-else>-</span>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-tab-pane>

        <!-- 事件 -->
        <el-tab-pane label="事件" name="events">
          <el-table :data="events" style="width: 100%">
            <el-table-column label="类型" width="100">
              <template #default="{ row }">
                <el-tag :type="row.type === 'Normal' ? 'success' : 'warning'" size="small">
                  {{ row.type }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="reason" label="原因" width="200" />
            <el-table-column prop="message" label="消息" min-width="400" />
            <el-table-column label="次数" width="80">
              <template #default="{ row }">
                {{ row.count || 1 }}
              </template>
            </el-table-column>
            <el-table-column label="时间" width="180">
              <template #default="{ row }">
                {{ formatDate(row.lastTimestamp || row.firstTimestamp) }}
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- YAML -->
        <el-tab-pane label="YAML" name="yaml">
          <pre class="yaml-content">{{ formatYaml(deployment) }}</pre>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 扩缩容对话框 -->
    <el-dialog v-model="scaleDialogVisible" title="调整副本数" width="400px">
      <el-form>
        <el-form-item label="副本数">
          <el-input-number v-model="scaleReplicas" :min="0" :max="100" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="scaleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleScale" :loading="scaling">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Refresh, Delete, Document, Edit, ArrowDown, Download, 
  RefreshRight, Box, MoreFilled 
} from '@element-plus/icons-vue'
import { 
  getDeployment, 
  scaleDeployment, 
  deleteDeployment as apiDeleteDeployment,
  restartDeployment as apiRestartDeployment 
} from '@/api/cluster'
import { listPods, deletePod as apiDeletePod } from '@/api/pod'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const deployment = ref<any>(null)
const pods = ref<any[]>([])
const loadingPods = ref(false)
const events = ref<any[]>([])
const activeTab = ref('overview')
const podMetrics = ref<Record<string, any>>({})

// 扩缩容
const scaleDialogVisible = ref(false)
const scaleReplicas = ref(1)
const scaling = ref(false)

const namespace = route.params.namespace as string
const name = route.params.name as string

const formatDate = (date: string) => {
  return date ? dayjs(date).format('YYYY-MM-DD HH:mm:ss') : 'N/A'
}

const formatYaml = (obj: any) => {
  return JSON.stringify(obj, null, 2)
}

const getRunningTime = () => {
  try {
    if (!deployment.value?.metadata?.creationTimestamp) return 'N/A'
    return dayjs(deployment.value.metadata.creationTimestamp).fromNow()
  } catch (error) {
    console.error('getRunningTime error:', error)
    return 'N/A'
  }
}

const getMainImage = () => {
  if (!deployment.value) return 'N/A'
  const containers = deployment.value?.spec?.template?.spec?.containers
  if (!containers || !Array.isArray(containers) || containers.length === 0) return 'N/A'
  return containers[0]?.image || 'N/A'
}

const getPorts = () => {
  if (!deployment.value) return '-'
  const containers = deployment.value?.spec?.template?.spec?.containers
  if (!containers || !Array.isArray(containers) || containers.length === 0) return '-'
  const ports = containers[0]?.ports
  if (!ports || !Array.isArray(ports) || ports.length === 0) return '-'
  return ports.map((p: any) => `${p.containerPort}/${p.protocol}`).join(', ')
}

const getInternalAccess = () => {
  if (!deployment.value?.metadata?.name) return '-'
  return `${deployment.value.metadata.name}.${namespace}.svc.cluster.local`
}

const getExternalAccess = () => {
  return '-'
}

const getStatusType = () => {
  try {
    if (!deployment.value) return 'info'
    const ready = deployment.value?.status?.readyReplicas || 0
    const desired = deployment.value?.spec?.replicas || 0
    if (ready === desired && ready > 0) return 'success'
    if (ready === 0) return 'danger'
    return 'warning'
  } catch (error) {
    console.error('getStatusType error:', error)
    return 'info'
  }
}

const getStatusText = () => {
  try {
    if (!deployment.value) return '未知'
    const ready = deployment.value?.status?.readyReplicas || 0
    const desired = deployment.value?.spec?.replicas || 0
    if (ready === desired && ready > 0) return '运行中'
    if (ready === 0) return '已终止'
    return '部分就绪'
  } catch (error) {
    console.error('getStatusText error:', error)
    return '未知'
  }
}

const getReplicaPercentage = () => {
  try {
    if (!deployment.value) return 0
    const ready = deployment.value?.status?.readyReplicas || 0
    const desired = deployment.value?.spec?.replicas || 1
    return Math.round((ready / desired) * 100)
  } catch (error) {
    console.error('getReplicaPercentage error:', error)
    return 0
  }
}

const getPodStatusType = (phase: string) => {
  const map: Record<string, any> = {
    Running: 'success',
    Pending: 'warning',
    Failed: 'danger',
    Succeeded: 'success'
  }
  return map[phase] || 'info'
}

const getPodStatusText = (phase: string) => {
  const map: Record<string, string> = {
    Running: '运行中',
    Pending: '等待中',
    Failed: '失败',
    Succeeded: '已完成'
  }
  return map[phase] || phase
}

const getRunningContainers = (pod: any) => {
  if (!pod.status?.containerStatuses) return 0
  return pod.status.containerStatuses.filter((s: any) => s.state.running).length
}

const getPodRestarts = (pod: any) => {
  if (!pod.status?.containerStatuses) return 0
  return pod.status.containerStatuses.reduce((sum: number, s: any) => sum + (s.restartCount || 0), 0)
}

const loadDetail = async () => {
  loading.value = true
  try {
    // 第一步：加载 Deployment
    console.log('🚀 开始加载 Deployment:', namespace, name)
    deployment.value = await getDeployment(namespace, name)
    console.log('✅ Deployment 加载成功:', deployment.value)
    
    if (!deployment.value || typeof deployment.value !== 'object') {
      throw new Error('Invalid deployment data')
    }
    
    scaleReplicas.value = deployment.value?.spec?.replicas || 1
    
    // 第二步：Deployment 加载完成后，再加载 Pods 和 Events
    console.log('🚀 开始加载 Pods 和 Events...')
    await loadPods()
    await loadEvents()
    console.log('✅ 所有数据加载完成')
  } catch (error: any) {
    console.error('❌ 加载 Deployment 详情失败:', error)
    ElMessage.error('加载失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

const loadPods = async () => {
  console.log('📦 loadPods() 开始执行...')
  loadingPods.value = true
  
  try {
    // 确保 Deployment 已加载
    if (!deployment.value) {
      console.error('❌ Deployment is null, cannot load pods')
      pods.value = []
      return
    }

    // 获取 Deployment 的 selector
    const selector = deployment.value?.spec?.selector?.matchLabels
    console.log('🎯 Deployment selector:', JSON.stringify(selector, null, 2))
    
    if (!selector || Object.keys(selector).length === 0) {
      console.error('❌ Deployment has no selector!')
      pods.value = []
      return
    }
    
    // 构建 labelSelector 字符串: "key1=value1,key2=value2"
    const labelSelector = Object.entries(selector)
      .map(([key, value]) => `${key}=${value}`)
      .join(',')
    
    console.log(`📡 准备请求 Pods API:`)
    console.log(`   - namespace: ${namespace}`)
    console.log(`   - labelSelector: ${labelSelector}`)
    
    // 使用 labelSelector 直接从后端过滤 Pods
    const result = await listPods(namespace, labelSelector)
    console.log('✅ Pods API 返回结果:', result)
    
    // result 已经通过拦截器解包
    pods.value = result?.items || []
    
    console.log(`🎉 成功获取 ${pods.value.length} 个 Pods`)
    
    if (pods.value.length > 0) {
      console.log('Pods 列表:', pods.value.map((p: any) => p.metadata?.name))
    } else {
      console.warn(`⚠️ 在 namespace "${namespace}" 中使用选择器 "${labelSelector}" 未找到任何 Pods`)
    }

    // 模拟 metrics 数据
    if (Array.isArray(pods.value)) {
      pods.value.forEach(pod => {
        if (pod?.metadata?.name) {
          podMetrics.value[pod.metadata.name] = {
            cpuPercent: Math.random() * 100,
            cpuUsage: `${(Math.random() * 500).toFixed(0)}m`,
            memPercent: Math.random() * 100,
            memUsage: `${(Math.random() * 1024).toFixed(0)}Mi`
          }
        }
      })
    }
  } catch (error) {
    console.error('加载 Pods 失败:', error)
    pods.value = []
  } finally {
    loadingPods.value = false
  }
}

const loadEvents = async () => {
  try {
    const response = await fetch(`/api/v1/namespaces/${namespace}/events?fieldSelector=involvedObject.name=${name}`)
    if (response.ok) {
      const data = await response.json()
      events.value = data?.data?.items || data?.items || []
    } else {
      console.log('Events API 返回:', response.status)
      events.value = []
    }
  } catch (error) {
    console.error('加载 Events 失败:', error)
    events.value = []
  }
}

const showScaleDialog = () => {
  scaleDialogVisible.value = true
}

const handleScale = async () => {
  scaling.value = true
  try {
    await scaleDeployment(namespace, name, scaleReplicas.value)
    ElMessage.success('扩缩容成功')
    scaleDialogVisible.value = false
    loadDetail()
  } catch (error: any) {
    ElMessage.error('扩缩容失败: ' + (error.message || '未知错误'))
  } finally {
    scaling.value = false
  }
}

const restartDeployment = async () => {
  try {
    await ElMessageBox.confirm('确定要重启 Deployment 吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await apiRestartDeployment(namespace, name)
    ElMessage.success('重启成功')
    loadDetail()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('重启失败')
    }
  }
}

const showEditDialog = () => {
  activeTab.value = 'yaml'
  ElMessage.info('请在 YAML 标签页查看配置，编辑功能即将上线')
}

const handleDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除 Deployment ${name} 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await apiDeleteDeployment(namespace, name)
    ElMessage.success('删除成功')
    goBack()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const viewPodDetail = (pod: any) => {
  router.push(`/workloads/pods/${pod.metadata.namespace}/${pod.metadata.name}`)
}

const viewPodLogs = (pod: any) => {
  router.push(`/workloads/pods/${pod.metadata.namespace}/${pod.metadata.name}`)
}

const deletePod = async (pod: any) => {
  try {
    await ElMessageBox.confirm(`确定要删除 Pod ${pod.metadata.name} 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await apiDeletePod(pod.metadata.namespace, pod.metadata.name)
    ElMessage.success('删除成功')
    loadPods()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const showLogs = () => {
  if (pods.value.length === 0) {
    ElMessage.warning('暂无可用的 Pod')
    return
  }
  viewPodLogs(pods.value[0])
}

const downloadYaml = () => {
  if (!deployment.value) {
    ElMessage.warning('Deployment 数据未加载')
    return
  }
  const yaml = formatYaml(deployment.value)
  const blob = new Blob([yaml], { type: 'text/yaml' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${name}-deployment.yaml`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  ElMessage.success('YAML 已下载')
}

const goBack = () => {
  router.push('/workloads/deployments')
}

onMounted(() => {
  loadDetail()
})
</script>

<style scoped>
.deployment-detail-container {
  padding: 20px;
}

.info-card {
  margin-top: 20px;
  background: #fff;
}

.info-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  color: #909399;
  font-size: 14px;
  flex-shrink: 0;
}

.info-value {
  color: #303133;
  font-size: 14px;
  font-weight: 500;
}

.image-text {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.replica-progress {
  position: fixed;
  right: 40px;
  top: 200px;
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  text-align: center;
  z-index: 100;
}

.percentage-value {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.percentage-label {
  font-size: 14px;
  color: #909399;
  margin-top: 5px;
}

.replica-info {
  margin-top: 15px;
  text-align: left;
}

.replica-item {
  display: flex;
  justify-content: space-between;
  margin: 8px 0;
  font-size: 13px;
}

.replica-item .label {
  color: #909399;
}

.replica-item .value {
  color: #303133;
  font-weight: 600;
}

.content-card {
  margin-top: 20px;
}

.section {
  margin-bottom: 30px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e4e7ed;
}

.pods-table {
  width: 100%;
}

.pod-time {
  font-size: 12px;
  color: #909399;
  margin-top: 3px;
}

.monitor-card {
  text-align: center;
  padding: 30px;
  background: #f5f7fa;
  border-radius: 8px;
  border: 1px solid #e4e7ed;
}

.monitor-value {
  font-size: 36px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 10px;
}

.monitor-label {
  font-size: 14px;
  color: #909399;
}

.container-card {
  background: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 15px;
}

.container-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.container-left {
  display: flex;
  align-items: center;
  gap: 15px;
}

.container-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  background: #ecf5ff;
  border-radius: 8px;
}

.container-info {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.container-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.container-image {
  font-size: 12px;
  color: #909399;
  font-family: 'Consolas', 'Monaco', monospace;
}

.container-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.meta-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 5px;
}

.meta-label {
  font-size: 12px;
  color: #909399;
}

.meta-value {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.yaml-content {
  background-color: #f5f7fa;
  padding: 15px;
  border-radius: 4px;
  overflow-x: auto;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
}
</style>

