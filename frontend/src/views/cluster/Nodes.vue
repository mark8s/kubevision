<template>
  <div class="nodes-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>节点列表</span>
          <el-button type="primary" @click="loadNodes" :icon="Refresh">刷新</el-button>
        </div>
      </template>

      <el-table :data="nodes" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getNodeStatus(row) === 'Ready' ? 'success' : 'danger'">
              {{ getNodeStatus(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="150">
          <template #default="{ row }">
            {{ getNodeRoles(row) }}
          </template>
        </el-table-column>
        <el-table-column label="版本" width="150">
          <template #default="{ row }">
            {{ row.status.nodeInfo.kubeletVersion }}
          </template>
        </el-table-column>
        <el-table-column label="CPU" width="120">
          <template #default="{ row }">
            {{ (row.status.capacity.cpu / 1).toFixed(0) }} cores
          </template>
        </el-table-column>
        <el-table-column label="内存" width="120">
          <template #default="{ row }">
            {{ formatMemory(row.status.capacity.memory) }}
          </template>
        </el-table-column>
        <el-table-column label="Pod 容量" width="100">
          <template #default="{ row }">
            {{ row.status.capacity.pods }}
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
import { listNodes } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const nodes = ref<any[]>([])

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const formatMemory = (memory: string) => {
  const value = parseInt(memory.replace('Ki', ''))
  return (value / 1024 / 1024).toFixed(2) + ' GB'
}

const getNodeStatus = (node: any) => {
  const condition = node.status.conditions.find((c: any) => c.type === 'Ready')
  return condition?.status === 'True' ? 'Ready' : 'NotReady'
}

const getNodeRoles = (node: any) => {
  const labels = node.metadata.labels || {}
  const roles = Object.keys(labels)
    .filter(key => key.startsWith('node-role.kubernetes.io/'))
    .map(key => key.replace('node-role.kubernetes.io/', ''))
  return roles.length > 0 ? roles.join(', ') : '-'
}

const loadNodes = async () => {
  loading.value = true
  try {
    nodes.value = await listNodes()
  } catch (error) {
    ElMessage.error('加载节点失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadNodes()
})
</script>

<style scoped>
.nodes-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

