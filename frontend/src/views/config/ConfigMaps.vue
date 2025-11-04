<template>
  <div class="configmaps-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>ConfigMaps 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadConfigMaps" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadConfigMaps" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="configmaps" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column label="数据项" width="100">
          <template #default="{ row }">
            {{ Object.keys(row.data || {}).length }}
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.metadata.creationTimestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewConfigMap(row)" :icon="View">查看</el-button>
            <el-button size="small" type="danger" @click="deleteConfigMap(row)" :icon="Delete">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 查看对话框 -->
    <el-dialog v-model="viewDialogVisible" title="ConfigMap 详情" width="60%">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="名称">{{ currentConfigMap?.metadata.name }}</el-descriptions-item>
        <el-descriptions-item label="命名空间">{{ currentConfigMap?.metadata.namespace }}</el-descriptions-item>
      </el-descriptions>
      <el-divider>数据</el-divider>
      <div v-for="(value, key) in currentConfigMap?.data" :key="key" style="margin-bottom: 10px">
        <div style="font-weight: bold; margin-bottom: 5px">{{ key }}:</div>
        <pre class="data-content">{{ value }}</pre>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, View, Delete } from '@element-plus/icons-vue'
import { listConfigMaps, deleteConfigMap as apiDeleteConfigMap, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const configmaps = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')
const viewDialogVisible = ref(false)
const currentConfigMap = ref<any>(null)

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadConfigMaps = async () => {
  loading.value = true
  try {
    const result = await listConfigMaps(selectedNamespace.value)
    configmaps.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 ConfigMaps 失败')
  } finally {
    loading.value = false
  }
}

const loadNamespaces = async () => {
  try {
    namespaces.value = await listNamespaces()
  } catch (error) {
    console.error('加载命名空间失败:', error)
  }
}

const viewConfigMap = (configmap: any) => {
  currentConfigMap.value = configmap
  viewDialogVisible.value = true
}

const deleteConfigMap = async (configmap: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 ConfigMap ${configmap.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteConfigMap(configmap.metadata.namespace, configmap.metadata.name)
    ElMessage.success('删除成功')
    loadConfigMaps()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadConfigMaps()
})
</script>

<style scoped>
.configmaps-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.data-content {
  background-color: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  overflow-x: auto;
}
</style>

