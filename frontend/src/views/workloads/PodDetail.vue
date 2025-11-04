<template>
  <div class="pod-detail-container">
    <el-page-header @back="goBack" title="返回">
      <template #content>
        <span class="text-large font-600 mr-3">Pod 详情</span>
      </template>
      <template #extra>
        <el-button @click="loadDetail" :icon="Refresh">刷新</el-button>
        <el-button @click="showLogs" :icon="Document">查看日志</el-button>
        <el-button type="danger" @click="handleDelete" :icon="Delete">删除</el-button>
      </template>
    </el-page-header>

    <!-- 顶部信息卡片 -->
    <el-card class="info-card" v-if="pod">
      <el-row :gutter="20">
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">集群:</span>
            <span class="info-value">{{ pod.metadata.clusterName || 'default' }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">环境:</span>
            <span class="info-value">{{ pod.metadata.namespace }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">项目:</span>
            <span class="info-value">{{ pod.metadata.labels?.app || '-' }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">容器组IP地址:</span>
            <span class="info-value">{{ pod.status.podIP || 'N/A' }}</span>
          </div>
        </el-col>
      </el-row>
      <el-row :gutter="20" style="margin-top: 15px">
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">状态:</span>
            <el-tag :type="getStatusType(pod.status.phase)" size="small" style="margin-left: 5px">
              {{ getStatusText(pod.status.phase) }} ({{ getRunningCount() }}/{{ pod.spec.containers.length }})
            </el-tag>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">节点:</span>
            <span class="info-value">{{ formatNodeName(pod.spec.nodeName, pod.status.hostIP) }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">重启次数:</span>
            <span class="info-value">{{ getTotalRestarts() }}</span>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="info-item">
            <span class="info-label">创建时间:</span>
            <span class="info-value">{{ formatDate(pod.metadata.creationTimestamp) }}</span>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 主内容标签页 -->
    <el-card class="content-card" v-loading="loading">
      <el-tabs v-model="activeTab" v-if="pod">
        <!-- 实例状态 -->
        <el-tab-pane label="实例状态" name="status">
          <!-- 容器列表 -->
          <div class="section">
            <div class="section-title">容器</div>
            <div v-for="(container, index) in pod.spec.containers" :key="index" class="container-card">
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
                  <el-tag :type="getContainerStatusType(container.name)" size="large" class="status-tag">
                    {{ getContainerStatus(container.name) }}
                  </el-tag>
                  <div class="meta-item">
                    <span class="meta-label">状态</span>
                  </div>
                  <div class="meta-item">
                    <span class="meta-value">{{ getContainerRestarts(container.name) }}</span>
                    <span class="meta-label">重启次数</span>
                  </div>
                  <div class="meta-item" v-if="container.ports && container.ports.length > 0">
                    <span class="meta-value">{{ container.ports.map(p => `${p.containerPort}/${p.protocol}`).join(', ') }}</span>
                    <span class="meta-label">端口</span>
                  </div>
                  <div class="container-actions">
                    <el-button size="small" @click="showContainerLogs(container.name)" plain>查看日志</el-button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 卷配置 -->
          <div class="section" v-if="pod.spec.volumes && pod.spec.volumes.length > 0">
            <div class="section-title">卷</div>
            <el-table :data="pod.spec.volumes" class="volume-table" :show-header="true">
              <el-table-column label="名称" min-width="180">
                <template #default="{ row }">
                  <div class="volume-name">
                    <el-icon :size="18" color="#909399"><Folder /></el-icon>
                    <span>{{ row.name }}</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="类型" width="180">
                <template #default="{ row }">
                  <el-tag size="small">{{ getVolumeType(row) }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column label="hostPath" min-width="250">
                <template #default="{ row }">
                  {{ getVolumeHostPath(row) }}
                </template>
              </el-table-column>
              <el-table-column label="可读写" width="100" align="center">
                <template #default="{ row }">
                  {{ getVolumeAccessMode(row) }}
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
            <el-table-column prop="reason" label="原因" width="180" />
            <el-table-column prop="message" label="消息" min-width="300" />
            <el-table-column label="次数" width="80">
              <template #default="{ row }">
                {{ row.count || 1 }}
              </template>
            </el-table-column>
            <el-table-column label="首次时间" width="180">
              <template #default="{ row }">
                {{ formatDate(row.firstTimestamp) }}
              </template>
            </el-table-column>
            <el-table-column label="最后时间" width="180">
              <template #default="{ row }">
                {{ formatDate(row.lastTimestamp) }}
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 日志对话框 -->
    <el-dialog v-model="logsDialogVisible" :title="`Pod 日志 - ${selectedContainer || pod?.spec.containers[0]?.name}`" width="80%" top="5vh">
      <div class="logs-controls">
        <el-select v-model="selectedContainer" placeholder="选择容器" style="width: 200px" @change="restartLogs">
          <el-option v-for="container in pod?.spec.containers" :key="container.name" :label="container.name" :value="container.name" />
        </el-select>
        <div>
          <el-checkbox v-model="autoScroll" style="margin-right: 10px">自动滚动</el-checkbox>
          <el-tag :type="logsStatus === 'connected' ? 'success' : 'info'" size="small" style="margin-right: 10px">
            {{ logsStatus === 'connected' ? '已连接' : '未连接' }}
          </el-tag>
          <el-button size="small" @click="clearLogs">清空</el-button>
          <el-button size="small" @click="downloadLogs">下载</el-button>
          <el-button size="small" type="primary" v-if="logsStatus === 'connected'" @click="stopLogs">停止</el-button>
          <el-button size="small" type="primary" v-else @click="restartLogs">重新连接</el-button>
        </div>
      </div>
      <div ref="logsContainerRef" class="logs-container">
        <pre class="logs-content">{{ logs || '正在加载日志...' }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Delete, Document, Box, Folder } from '@element-plus/icons-vue'
import { getPod, getPodEvents, deletePod as apiDeletePod } from '@/api/pod'
import dayjs from 'dayjs'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const pod = ref<any>(null)
const events = ref<any[]>([])
const activeTab = ref('status')

// 日志相关
const logsDialogVisible = ref(false)
const selectedContainer = ref('')
const logs = ref('')
const logsContainerRef = ref<HTMLElement | null>(null)
const autoScroll = ref(true)
const logsStatus = ref('disconnected')
const ws = ref<WebSocket | null>(null)

const namespace = route.params.namespace as string
const name = route.params.name as string

const formatDate = (date: string) => {
  return date ? dayjs(date).format('YYYY-MM-DD HH:mm:ss') : 'N/A'
}

const formatNodeName = (nodeName: string, hostIP: string) => {
  if (!nodeName) return 'N/A'
  return `${nodeName} (${hostIP || ''})`
}

const getStatusType = (phase: string) => {
  const map: Record<string, any> = {
    Running: 'success',
    Pending: 'warning',
    Succeeded: 'success',
    Failed: 'danger',
    Unknown: 'info'
  }
  return map[phase] || 'info'
}

const getStatusText = (phase: string) => {
  const map: Record<string, string> = {
    Running: '运行中',
    Pending: '等待中',
    Succeeded: '已完成',
    Failed: '失败',
    Unknown: '未知'
  }
  return map[phase] || phase
}

const getRunningCount = () => {
  if (!pod.value?.status?.containerStatuses) return 0
  return pod.value.status.containerStatuses.filter((s: any) => s.state.running).length
}

const getTotalRestarts = () => {
  if (!pod.value?.status?.containerStatuses) return 0
  return pod.value.status.containerStatuses.reduce((sum: number, s: any) => sum + (s.restartCount || 0), 0)
}

const getContainerStatus = (containerName: string) => {
  const status = pod.value?.status?.containerStatuses?.find((s: any) => s.name === containerName)
  if (!status) return 'Unknown'
  if (status.state.running) return 'Running'
  if (status.state.waiting) return status.state.waiting.reason || 'Waiting'
  if (status.state.terminated) return status.state.terminated.reason || 'Terminated'
  return 'Unknown'
}

const getContainerStatusType = (containerName: string) => {
  const status = getContainerStatus(containerName)
  if (status === 'Running') return 'success'
  if (status.includes('Waiting') || status.includes('Pending')) return 'warning'
  return 'danger'
}

const getContainerRestarts = (containerName: string) => {
  const status = pod.value?.status?.containerStatuses?.find((s: any) => s.name === containerName)
  return status?.restartCount || 0
}

const getVolumeType = (volume: any) => {
  const keys = Object.keys(volume).filter(k => k !== 'name')
  if (keys.length === 0) return '-'
  return keys[0]
}

const getVolumeHostPath = (volume: any) => {
  if (volume.hostPath) return volume.hostPath.path
  if (volume.configMap) return `ConfigMap: ${volume.configMap.name}`
  if (volume.secret) return `Secret: ${volume.secret.secretName}`
  if (volume.persistentVolumeClaim) return `PVC: ${volume.persistentVolumeClaim.claimName}`
  if (volume.emptyDir) return '临时卷'
  return '-'
}

const getVolumeAccessMode = (volume: any) => {
  // 检查该卷在容器中的挂载是否为只读
  if (!pod.value?.spec?.containers) return '可读写'
  for (const container of pod.value.spec.containers) {
    const mount = container.volumeMounts?.find((m: any) => m.name === volume.name)
    if (mount && mount.readOnly) return '只读'
  }
  return '可读写'
}

const loadDetail = async () => {
  loading.value = true
  try {
    const [podData, eventsData] = await Promise.all([
      getPod(namespace, name),
      getPodEvents(namespace, name)
    ])
    pod.value = podData
    events.value = eventsData?.items || []
  } catch (error: any) {
    ElMessage.error('加载失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

const showLogs = () => {
  if (!pod.value) return
  selectedContainer.value = pod.value.spec.containers[0]?.name || ''
  logsDialogVisible.value = true
  nextTick(() => {
    connectWebSocket()
  })
}

const showContainerLogs = (containerName: string) => {
  selectedContainer.value = containerName
  logsDialogVisible.value = true
  nextTick(() => {
    connectWebSocket()
  })
}

const connectWebSocket = () => {
  const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${wsProtocol}//${window.location.host}/api/v1/pods/${namespace}/${name}/logs/stream?container=${selectedContainer.value}`
  
  logs.value = ''
  logsStatus.value = 'connecting'

  ws.value = new WebSocket(wsUrl)

  ws.value.onopen = () => {
    logsStatus.value = 'connected'
    ElMessage.success('日志连接成功')
  }

  ws.value.onmessage = (event) => {
    logs.value += event.data
    if (autoScroll.value) {
      nextTick(() => {
        if (logsContainerRef.value) {
          logsContainerRef.value.scrollTop = logsContainerRef.value.scrollHeight
        }
      })
    }
  }

  ws.value.onerror = (error) => {
    console.error('WebSocket 错误:', error)
    logsStatus.value = 'disconnected'
    ElMessage.error('日志连接失败')
  }

  ws.value.onclose = () => {
    logsStatus.value = 'disconnected'
  }
}

const stopLogs = () => {
  if (ws.value) {
    ws.value.close()
    ws.value = null
    logsStatus.value = 'disconnected'
  }
}

const restartLogs = () => {
  stopLogs()
  logs.value = ''
  nextTick(() => {
    connectWebSocket()
  })
}

const clearLogs = () => {
  logs.value = ''
}

const downloadLogs = () => {
  const blob = new Blob([logs.value], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${name}-${selectedContainer.value}-${Date.now()}.log`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

const handleDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除 Pod ${name} 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await apiDeletePod(namespace, name)
    ElMessage.success('删除成功')
    goBack()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const goBack = () => {
  router.push('/workloads/pods')
}

onMounted(() => {
  loadDetail()
})

onUnmounted(() => {
  if (ws.value) {
    ws.value.close()
  }
})
</script>

<style scoped>
.pod-detail-container {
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
}

.info-value {
  color: #303133;
  font-size: 14px;
  font-weight: 500;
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

.container-card {
  background: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 15px;
  transition: all 0.3s;
}

.container-card:hover {
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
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

.status-tag {
  font-weight: 500;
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

.container-actions {
  display: flex;
  gap: 10px;
}

.volume-table {
  width: 100%;
}

.volume-name {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
}

.logs-controls {
  display: flex;
  justify-content: space-between;
  margin-bottom: 15px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 4px;
}

.logs-container {
  height: 600px;
  overflow-y: auto;
  background: #1e1e1e;
  border-radius: 4px;
  padding: 15px;
}

.logs-content {
  color: #d4d4d4;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
