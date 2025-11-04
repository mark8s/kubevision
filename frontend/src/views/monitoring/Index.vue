<template>
  <div class="monitoring-container">
    <el-tabs v-model="activeTab" type="border-card">
      <!-- 告警规则 -->
      <el-tab-pane label="告警规则" name="alerts">
        <div class="tab-header">
          <el-button type="primary" @click="showCreateAlertDialog" :icon="Plus">创建告警</el-button>
          <el-button type="primary" @click="loadAlerts" :icon="Refresh">刷新</el-button>
        </div>

        <el-table :data="alerts" style="width: 100%; margin-top: 20px" v-loading="loadingAlerts">
          <el-table-column prop="name" label="名称" min-width="150" />
          <el-table-column prop="type" label="资源类型" width="120" />
          <el-table-column prop="metric" label="监控指标" width="120" />
          <el-table-column label="阈值" width="150">
            <template #default="{ row }">
              {{ row.operator }} {{ row.threshold }}
            </template>
          </el-table-column>
          <el-table-column label="严重程度" width="120">
            <template #default="{ row }">
              <el-tag :type="getSeverityType(row.severity)">
                {{ row.severity }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-switch v-model="row.enabled" disabled />
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="180">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="editAlert(row)" :icon="Edit">编辑</el-button>
              <el-button size="small" type="danger" @click="deleteAlert(row)" :icon="Delete">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 告警历史 -->
      <el-tab-pane label="告警历史" name="history">
        <div class="tab-header">
          <el-select v-model="historyFilter.severity" placeholder="严重程度" style="width: 150px; margin-right: 10px" clearable>
            <el-option label="Info" value="info" />
            <el-option label="Warning" value="warning" />
            <el-option label="Critical" value="critical" />
          </el-select>
          <el-select v-model="historyFilter.status" placeholder="状态" style="width: 150px; margin-right: 10px" clearable>
            <el-option label="Firing" value="firing" />
            <el-option label="Resolved" value="resolved" />
          </el-select>
          <el-button type="primary" @click="loadAlertHistory" :icon="Search">查询</el-button>
        </div>

        <el-table :data="alertHistory" style="width: 100%; margin-top: 20px" v-loading="loadingHistory">
          <el-table-column prop="alert_name" label="告警名称" min-width="150" />
          <el-table-column prop="resource_name" label="资源名称" width="150" />
          <el-table-column label="严重程度" width="120">
            <template #default="{ row }">
              <el-tag :type="getSeverityType(row.severity)">
                {{ row.severity }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="message" label="消息" min-width="200" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'firing' ? 'danger' : 'success'">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="开始时间" width="180">
            <template #default="{ row }">
              {{ formatDate(row.starts_at) }}
            </template>
          </el-table-column>
          <el-table-column label="结束时间" width="180">
            <template #default="{ row }">
              {{ row.ends_at ? formatDate(row.ends_at) : '-' }}
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 监控指标 -->
      <el-tab-pane label="监控指标" name="metrics">
        <el-row :gutter="20">
          <el-col :span="24">
            <el-card>
              <template #header>
                <div class="card-header">
                  <span>节点资源监控</span>
                  <el-button size="small" @click="loadNodeMetrics" :icon="Refresh">刷新</el-button>
                </div>
              </template>
              <el-table :data="nodeMetrics" v-loading="loadingMetrics">
                <el-table-column prop="name" label="节点名称" min-width="150" />
                <el-table-column label="CPU 使用" width="200">
                  <template #default="{ row }">
                    {{ (row.usage.cpu / 1000).toFixed(2) }} cores
                  </template>
                </el-table-column>
                <el-table-column label="内存使用" width="200">
                  <template #default="{ row }">
                    {{ (row.usage.memory / 1024 / 1024 / 1024).toFixed(2) }} GB
                  </template>
                </el-table-column>
                <el-table-column label="采集时间" width="180">
                  <template #default="{ row }">
                    {{ formatDate(row.timestamp) }}
                  </template>
                </el-table-column>
              </el-table>
            </el-card>
          </el-col>
        </el-row>
      </el-tab-pane>
    </el-tabs>

    <!-- 创建/编辑告警对话框 -->
    <el-dialog v-model="alertDialogVisible" :title="isEdit ? '编辑告警' : '创建告警'" width="600px">
      <el-form :model="alertForm" label-width="100px">
        <el-form-item label="告警名称" required>
          <el-input v-model="alertForm.name" placeholder="请输入告警名称" />
        </el-form-item>
        <el-form-item label="资源类型" required>
          <el-select v-model="alertForm.type" placeholder="选择资源类型" style="width: 100%">
            <el-option label="Node" value="node" />
            <el-option label="Pod" value="pod" />
            <el-option label="Deployment" value="deployment" />
          </el-select>
        </el-form-item>
        <el-form-item label="监控指标" required>
          <el-select v-model="alertForm.metric" placeholder="选择监控指标" style="width: 100%">
            <el-option label="CPU" value="cpu" />
            <el-option label="Memory" value="memory" />
            <el-option label="Disk" value="disk" />
          </el-select>
        </el-form-item>
        <el-form-item label="条件" required>
          <el-row :gutter="10">
            <el-col :span="8">
              <el-select v-model="alertForm.operator" placeholder="运算符">
                <el-option label=">" value=">" />
                <el-option label=">=" value=">=" />
                <el-option label="<" value="<" />
                <el-option label="<=" value="<=" />
                <el-option label="==" value="==" />
              </el-select>
            </el-col>
            <el-col :span="16">
              <el-input-number v-model="alertForm.threshold" :min="0" :max="100" style="width: 100%" />
            </el-col>
          </el-row>
        </el-form-item>
        <el-form-item label="持续时间">
          <el-input-number v-model="alertForm.duration" :min="0" placeholder="秒" style="width: 100%" />
        </el-form-item>
        <el-form-item label="严重程度" required>
          <el-select v-model="alertForm.severity" placeholder="选择严重程度" style="width: 100%">
            <el-option label="Info" value="info" />
            <el-option label="Warning" value="warning" />
            <el-option label="Critical" value="critical" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="alertDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveAlert">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus, Edit, Delete, Search } from '@element-plus/icons-vue'
import { 
  listAlerts, 
  createAlert, 
  updateAlert, 
  deleteAlert as apiDeleteAlert, 
  getAlertHistory,
  getNodeMetrics
} from '@/api/monitoring'
import dayjs from 'dayjs'

const activeTab = ref('alerts')
const loadingAlerts = ref(false)
const loadingHistory = ref(false)
const loadingMetrics = ref(false)
const alerts = ref<any[]>([])
const alertHistory = ref<any[]>([])
const nodeMetrics = ref<any[]>([])
const alertDialogVisible = ref(false)
const isEdit = ref(false)
const alertForm = ref({
  id: '',
  name: '',
  type: '',
  metric: '',
  operator: '>',
  threshold: 80,
  duration: 60,
  severity: 'warning'
})

const historyFilter = ref({
  severity: '',
  status: ''
})

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const getSeverityType = (severity: string) => {
  const types: Record<string, string> = {
    info: 'info',
    warning: 'warning',
    critical: 'danger'
  }
  return types[severity] || 'info'
}

const loadAlerts = async () => {
  loadingAlerts.value = true
  try {
    alerts.value = await listAlerts()
  } catch (error) {
    ElMessage.error('加载告警规则失败')
  } finally {
    loadingAlerts.value = false
  }
}

const loadAlertHistory = async () => {
  loadingHistory.value = true
  try {
    alertHistory.value = await getAlertHistory(historyFilter.value)
  } catch (error) {
    ElMessage.error('加载告警历史失败')
  } finally {
    loadingHistory.value = false
  }
}

const loadNodeMetrics = async () => {
  loadingMetrics.value = true
  try {
    nodeMetrics.value = await getNodeMetrics()
  } catch (error) {
    ElMessage.error('加载监控指标失败')
  } finally {
    loadingMetrics.value = false
  }
}

const showCreateAlertDialog = () => {
  isEdit.value = false
  alertForm.value = {
    id: '',
    name: '',
    type: '',
    metric: '',
    operator: '>',
    threshold: 80,
    duration: 60,
    severity: 'warning'
  }
  alertDialogVisible.value = true
}

const editAlert = (alert: any) => {
  isEdit.value = true
  alertForm.value = { ...alert }
  alertDialogVisible.value = true
}

const saveAlert = async () => {
  try {
    if (isEdit.value) {
      await updateAlert(alertForm.value.id, alertForm.value)
      ElMessage.success('更新成功')
    } else {
      await createAlert(alertForm.value)
      ElMessage.success('创建成功')
    }
    alertDialogVisible.value = false
    loadAlerts()
  } catch (error) {
    ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
  }
}

const deleteAlert = async (alert: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除告警规则 ${alert.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteAlert(alert.id)
    ElMessage.success('删除成功')
    loadAlerts()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadAlerts()
  loadAlertHistory()
  loadNodeMetrics()
})
</script>

<style scoped>
.monitoring-container {
  width: 100%;
}

.tab-header {
  display: flex;
  gap: 10px;
  margin-bottom: 10px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

