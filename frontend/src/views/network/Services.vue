<template>
  <div class="services-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Services 列表</span>
          <div>
            <el-select v-model="selectedNamespace" @change="loadServices" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
              <el-option label="所有命名空间" value="" />
              <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
            </el-select>
            <el-button type="primary" @click="loadServices" :icon="Refresh">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="services" style="width: 100%" v-loading="loading">
        <el-table-column label="名称" min-width="200">
          <template #default="{ row }">
            <el-link type="primary" @click="viewDetail(row)">
              {{ row.metadata.name }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
        <el-table-column prop="spec.type" label="类型" width="120" />
        <el-table-column label="Cluster IP" width="150">
          <template #default="{ row }">
            {{ row.spec.clusterIP || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="External IP" width="150">
          <template #default="{ row }">
            {{ getExternalIP(row) }}
          </template>
        </el-table-column>
        <el-table-column label="端口" min-width="200">
          <template #default="{ row }">
            {{ getPorts(row) }}
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.metadata.creationTimestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="deleteService(row)" :icon="Delete">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Delete } from '@element-plus/icons-vue'
import { listServices, deleteService as apiDeleteService, listNamespaces } from '@/api/cluster'
import dayjs from 'dayjs'

const router = useRouter()

const loading = ref(false)
const services = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const getExternalIP = (service: any) => {
  if (service.spec.type === 'LoadBalancer' && service.status.loadBalancer?.ingress) {
    return service.status.loadBalancer.ingress.map((i: any) => i.ip || i.hostname).join(', ')
  }
  return '-'
}

const getPorts = (service: any) => {
  if (!service.spec.ports) return '-'
  return service.spec.ports.map((p: any) => `${p.port}:${p.targetPort}/${p.protocol}`).join(', ')
}

const loadServices = async () => {
  loading.value = true
  try {
    const result = await listServices(selectedNamespace.value)
    services.value = result.items || []
  } catch (error) {
    ElMessage.error('加载 Services 失败')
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

const viewDetail = (service: any) => {
  router.push(`/network/services/${service.metadata.namespace}/${service.metadata.name}`)
}

const deleteService = async (service: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 Service ${service.metadata.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteService(service.metadata.namespace, service.metadata.name)
    ElMessage.success('删除成功')
    loadServices()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(() => {
  loadNamespaces()
  loadServices()
})
</script>

<style scoped>
.services-container {
  width: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

