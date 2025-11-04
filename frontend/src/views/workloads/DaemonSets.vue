<template>
  <div class="daemonsets-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>DaemonSets 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadDaemonSets" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadDaemonSets" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="daemonsets" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column label="期望" width="100">
          <template #default="{ row }">
            {{ row.status.desiredNumberScheduled || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="当前" width="100">
          <template #default="{ row }">
            {{ row.status.currentNumberScheduled || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="就绪" width="100">
          <template #default="{ row }">
            {{ row.status.numberReady || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="镜像" min-width="250">
          <template #default="{ row }">
            {{ row.spec.template.spec.containers[0]?.image || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.metadata.creationTimestamp) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { listDaemonSets, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const daemonsets = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadDaemonSets = async () => {
  loading.value = true
  try {
    const result = await listDaemonSets(selectedNamespace.value)
    daemonsets.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 DaemonSets 失败')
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

onMounted(() => {
  loadNamespaces()
  loadDaemonSets()
})
</script>

<style scoped>
.daemonsets-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

