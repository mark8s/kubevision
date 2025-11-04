<template>
  <div class="deployments-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Deployments 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadDeployments" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadDeployments" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="deployments" style="width: 100%" v-loading="loading">
        <el-table-column label="名称" min-width="200">
          <template #default="{ row }">
            <el-link type="primary" @click="viewDetail(row)">
              {{ row.metadata.name }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column label="就绪" width="120">
          <template #default="{ row }">
            {{ row.status.readyReplicas || 0 }}/{{ row.spec.replicas || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="更新副本数" width="120">
          <template #default="{ row }">
            {{ row.status.updatedReplicas || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="可用" width="120">
          <template #default="{ row }">
            {{ row.status.availableReplicas || 0 }}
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
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="scaleDeployment(row)" :icon="Operation">扩缩容</el-button>
            <el-button size="small" type="danger" @click="deleteDeployment(row)" :icon="Delete">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 扩缩容对话框 -->
    <el-dialog v-model="scaleDialogVisible" title="扩缩容" width="400px">
      <el-form>
        <el-form-item label="副本数">
          <el-input-number v-model="scaleReplicas" :min="0" :max="100" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="scaleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmScale">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Operation, Delete } from '@element-plus/icons-vue'

const router = useRouter()
import { listDeployments, deleteDeployment as apiDeleteDeployment, scaleDeployment as apiScaleDeployment, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const loading = ref(false)
const deployments = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')
const scaleDialogVisible = ref(false)
const currentDeployment = ref<any>(null)
const scaleReplicas = ref(1)

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadDeployments = async () => {
  loading.value = true
  try {
    const result = await listDeployments(selectedNamespace.value)
    deployments.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 Deployments 失败')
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

const viewDetail = (deployment: any) => {
  router.push(`/workloads/deployments/${deployment.metadata.namespace}/${deployment.metadata.name}`)
}

const scaleDeployment = (deployment: any) => {
  currentDeployment.value = deployment
  scaleReplicas.value = deployment.spec.replicas || 1
  scaleDialogVisible.value = true
}

const confirmScale = async () => {
  if (!currentDeployment.value) return
  try {
    await apiScaleDeployment(
      currentDeployment.value.metadata.namespace,
      currentDeployment.value.metadata.name,
      scaleReplicas.value
    )
    ElMessage.success('扩缩容成功')
    scaleDialogVisible.value = false
    loadDeployments()
  } catch (error) {
    ElMessage.error('扩缩容失败')
  }
}

const deleteDeployment = async (deployment: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 Deployment ${deployment.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteDeployment(deployment.metadata.namespace, deployment.metadata.name)
    ElMessage.success('删除成功')
    loadDeployments()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadDeployments()
})
</script>

<style scoped>
.deployments-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

