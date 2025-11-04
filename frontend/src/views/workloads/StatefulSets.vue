<template>
  <div class="statefulsets-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>StatefulSets 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadStatefulSets" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadStatefulSets" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="statefulsets" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column label="就绪" width="120">
          <template #default="{ row }">
            {{ row.status.readyReplicas || 0 }}/{{ row.spec.replicas || 0 }}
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
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="deleteStatefulSet(row)" :icon="Delete">删除</el-button>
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
import { listStatefulSets, deleteStatefulSet as apiDeleteStatefulSet, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const statefulsets = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadStatefulSets = async () => {
  loading.value = true
  try {
    const result = await listStatefulSets(selectedNamespace.value)
    statefulsets.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 StatefulSets 失败')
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

const deleteStatefulSet = async (statefulset: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 StatefulSet ${statefulset.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteStatefulSet(statefulset.metadata.namespace, statefulset.metadata.name)
    ElMessage.success('删除成功')
    loadStatefulSets()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadStatefulSets()
})
</script>

<style scoped>
.statefulsets-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

