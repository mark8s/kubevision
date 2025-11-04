<template>
  <div class="pods-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Pods 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadPods" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadPods" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="pods" style="width: 100%" v-loading="loading">
        <el-table-column label="名称" min-width="200">
          <template #default="{ row }">
            <el-link type="primary" @click="viewDetail(row)">
              {{ row.metadata.name }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status.phase)">
              {{ row.status.phase }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="就绪" width="100">
          <template #default="{ row }">
            {{ getReadyContainers(row) }}
          </template>
        </el-table-column>
        <el-table-column label="重启次数" width="100">
          <template #default="{ row }">
            {{ getRestartCount(row) }}
          </template>
        </el-table-column>
        <el-table-column prop="spec.nodeName" label="节点" width="150" />
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.metadata.creationTimestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewLogs(row)" :icon="Document">日志</el-button>
            <el-button size="small" type="danger" @click="deletePod(row)" :icon="Delete">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 日志对话框 -->
    <el-dialog v-model="logsDialogVisible" title="Pod 日志" width="80%">
      <el-select v-if="currentPod && currentPod.spec.containers.length > 1" 
        v-model="selectedContainer" 
        @change="loadLogs"
        style="margin-bottom: 10px; width: 200px">
        <el-option v-for="container in currentPod.spec.containers" 
          :key="container.name" 
          :label="container.name" 
          :value="container.name" />
      </el-select>
      <div class="logs-container">
        <pre>{{ logs }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Document, Delete } from '@element-plus/icons-vue'
import { listNamespaces } from '@/api/cluster'
import { listPods, deletePod as apiDeletePod, getPodLogs } from '@/api/pod'
import dayjs from 'dayjs'

const router = useRouter()

const loading = ref(false)
const pods = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')
const logsDialogVisible = ref(false)
const currentPod = ref<any>(null)
const selectedContainer = ref('')
const logs = ref('')

const getStatusType = (phase: string) => {
  const types: Record<string, string> = {
    Running: 'success',
    Pending: 'warning',
    Succeeded: 'info',
    Failed: 'danger',
    Unknown: 'info'
  }
  return types[phase] || 'info'
}

const getReadyContainers = (pod: any) => {
  const total = pod.status.containerStatuses?.length || 0
  const ready = pod.status.containerStatuses?.filter((s: any) => s.ready).length || 0
  return `${ready}/${total}`
}

const getRestartCount = (pod: any) => {
  return pod.status.containerStatuses?.reduce((sum: number, s: any) => sum + s.restartCount, 0) || 0
}

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const viewDetail = (pod: any) => {
  router.push(`/workloads/pods/${pod.metadata.namespace}/${pod.metadata.name}`)
}

const loadPods = async () => {
  loading.value = true
  try {
    const response = await listPods({ namespace: selectedNamespace.value })
    pods.value = response?.items || []
  } catch (error: any) {
    console.error('加载 Pods 失败:', error)
    const errorMsg = error?.response?.data?.message || error?.message || '加载 Pods 失败'
    ElMessage.error(errorMsg)
  } finally {
    loading.value = false
  }
}

const loadNamespaces = async () => {
  try {
    const response = await listNamespaces()
    namespaces.value = response?.items || []
  } catch (error) {
    console.error('加载命名空间失败:', error)
  }
}

const viewLogs = async (pod: any) => {
  currentPod.value = pod
  selectedContainer.value = pod.spec.containers[0].name
  logsDialogVisible.value = true
  await loadLogs()
}

const loadLogs = async () => {
  if (!currentPod.value) return
  try {
    const result = await getPodLogs(
      currentPod.value.metadata.namespace,
      currentPod.value.metadata.name,
      selectedContainer.value
    )
    logs.value = result.logs || '暂无日志'
  } catch (error) {
    logs.value = '加载日志失败'
  }
}

const deletePod = async (pod: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 Pod ${pod.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeletePod(pod.metadata.namespace, pod.metadata.name)
    ElMessage.success('删除成功')
    loadPods()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadPods()
})
</script>

<style scoped>
.pods-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logs-container {
  background-color: #1e1e1e;
  color: #d4d4d4;
  padding: 15px;
  border-radius: 4px;
  max-height: 500px;
  overflow-y: auto;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
}

.logs-container pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
