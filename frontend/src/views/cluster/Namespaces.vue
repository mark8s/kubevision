<template>
  <div class="namespaces-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>命名空间列表</span>
          <div>
            <el-button type="primary" @click="showCreateDialog" :icon="Plus">创建命名空间</el-button>
            <el-button type="primary" @click="loadNamespaces" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="namespaces" style="width: 100%" v-loading="loading">
        <el-table-column prop="metadata.name" label="名称" min-width="200" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="row.status.phase === 'Active' ? 'success' : 'info'">
              {{ row.status.phase }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="标签" min-width="250">
          <template #default="{ row }">
            <el-tag v-for="(value, key) in row.metadata.labels" :key="key" style="margin-right: 5px">
              {{ key }}: {{ value }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.metadata.creationTimestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button 
              size="small" 
              type="danger" 
              @click="deleteNamespace(row)" 
              :icon="Delete"
              :disabled="isSystemNamespace(row.metadata.name)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建对话框 -->
    <el-dialog v-model="createDialogVisible" title="创建命名空间" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="请输入命名空间名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createNamespace">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus, Delete } from '@element-plus/icons-vue'
import { listNamespaces, createNamespace as apiCreateNamespace, deleteNamespace as apiDeleteNamespace } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const namespaces = ref<any[]>([])
const createDialogVisible = ref(false)
const form = ref({
  name: ''
})

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const isSystemNamespace = (name: string) => {
  return ['default', 'kube-system', 'kube-public', 'kube-node-lease'].includes(name)
}

const loadNamespaces = async () => {
  loading.value = true
  try {
    namespaces.value = await listNamespaces()
  } catch (error) {
    ElMessage.error('加载命名空间失败')
  } finally {
    loading.value = false
  }
}

const showCreateDialog = () => {
  form.value.name = ''
  createDialogVisible.value = true
}

const createNamespace = async () => {
  if (!form.value.name) {
    ElMessage.warning('请输入命名空间名称')
    return
  }

  try {
    await apiCreateNamespace({ name: form.value.name })
    ElMessage.success('创建成功')
    createDialogVisible.value = false
    loadNamespaces()
  } catch (error) {
    ElMessage.error('创建失败')
  }
}

const deleteNamespace = async (namespace: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除命名空间 ${namespace.metadata.name} 吗？这将删除该命名空间下的所有资源！`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteNamespace(namespace.metadata.name)
    ElMessage.success('删除成功')
    loadNamespaces()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
})
</script>

<style scoped>
.namespaces-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

