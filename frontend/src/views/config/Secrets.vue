<template>
  <div class="secrets-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Secrets 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadSecrets" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadSecrets" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="secrets" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column prop="type" label="类型" width="200" />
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
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="deleteSecret(row)" :icon="Delete">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Delete } from '@element-plus/icons-vue'
import { listSecrets, deleteSecret as apiDeleteSecret, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const secrets = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadSecrets = async () => {
  loading.value = true
  try {
    const result = await listSecrets(selectedNamespace.value)
    secrets.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 Secrets 失败')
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

const deleteSecret = async (secret: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 Secret ${secret.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteSecret(secret.metadata.namespace, secret.metadata.name)
    ElMessage.success('删除成功')
    loadSecrets()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadSecrets()
})
</script>

<style scoped>
.secrets-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

