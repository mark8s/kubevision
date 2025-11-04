<template>
  <div class="service-detail-container">
    <el-page-header @back="goBack" title="返回">
      <template #content>
        <span class="text-large font-600 mr-3">Service 详情</span>
      </template>
      <template #extra>
        <el-button @click="loadDetail" :icon="Refresh">刷新</el-button>
        <el-button @click="showEdit" :icon="Edit" type="primary">编辑</el-button>
        <el-button type="danger" @click="handleDelete" :icon="Delete">删除</el-button>
      </template>
    </el-page-header>

    <el-card v-loading="loading" style="margin-top: 20px">
      <el-tabs v-model="activeTab" v-if="service">
        <!-- 基本信息 -->
        <el-tab-pane label="基本信息" name="info">
          <el-descriptions :column="2" border size="large">
            <el-descriptions-item label="名称">{{ service.metadata.name }}</el-descriptions-item>
            <el-descriptions-item label="命名空间">{{ service.metadata.namespace }}</el-descriptions-item>
            <el-descriptions-item label="类型">
              <el-tag>{{ service.spec.type }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="Cluster IP">{{ service.spec.clusterIP }}</el-descriptions-item>
            <el-descriptions-item label="Session Affinity">{{ service.spec.sessionAffinity }}</el-descriptions-item>
            <el-descriptions-item label="UID" :span="2">
              <span style="font-size: 12px; font-family: monospace">{{ service.metadata.uid }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="创建时间" :span="2">
              {{ formatDate(service.metadata.creationTimestamp) }}
            </el-descriptions-item>
          </el-descriptions>

          <!-- 标签 -->
          <div style="margin-top: 30px">
            <h3>标签</h3>
            <el-divider style="margin: 10px 0" />
            <el-tag v-for="(value, key) in service.metadata.labels" :key="key" style="margin: 5px" size="large">
              {{ key }}: {{ value }}
            </el-tag>
            <el-empty v-if="!service.metadata.labels || Object.keys(service.metadata.labels).length === 0" 
              description="无标签" 
              :image-size="80" />
          </div>

          <!-- Selector -->
          <div style="margin-top: 30px">
            <h3>Selector (选择器)</h3>
            <el-divider style="margin: 10px 0" />
            <el-tag v-for="(value, key) in service.spec.selector" :key="key" style="margin: 5px" type="info" size="large">
              {{ key }}: {{ value }}
            </el-tag>
            <el-empty v-if="!service.spec.selector || Object.keys(service.spec.selector).length === 0" 
              description="无选择器" 
              :image-size="80" />
          </div>
        </el-tab-pane>

        <!-- 端口配置 -->
        <el-tab-pane label="端口" name="ports">
          <el-table :data="service.spec.ports" style="width: 100%">
            <el-table-column prop="name" label="名称" width="150" />
            <el-table-column prop="protocol" label="协议" width="100" />
            <el-table-column prop="port" label="端口" width="100" />
            <el-table-column prop="targetPort" label="目标端口" width="120" />
            <el-table-column prop="nodePort" label="节点端口" width="120">
              <template #default="{ row }">
                {{ row.nodePort || '-' }}
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- Endpoints -->
        <el-tab-pane label="Endpoints" name="endpoints">
          <el-button @click="loadEndpoints" :loading="loadingEndpoints" style="margin-bottom: 15px" :icon="Refresh">
            刷新 Endpoints
          </el-button>
          <div v-if="endpoints">
            <div v-for="(subset, index) in endpoints.subsets" :key="index" style="margin-bottom: 20px">
              <h4>Subset {{ index + 1 }}</h4>
              <el-table :data="subset.addresses" style="width: 100%" size="small">
                <el-table-column label="IP" width="150">
                  <template #default="{ row }">
                    {{ row.ip }}
                  </template>
                </el-table-column>
                <el-table-column label="主机名" width="200">
                  <template #default="{ row }">
                    {{ row.hostname || '-' }}
                  </template>
                </el-table-column>
                <el-table-column label="节点名">
                  <template #default="{ row }">
                    {{ row.nodeName || '-' }}
                  </template>
                </el-table-column>
                <el-table-column label="目标引用">
                  <template #default="{ row }">
                    <span v-if="row.targetRef">
                      {{ row.targetRef.kind }}/{{ row.targetRef.name }}
                    </span>
                    <span v-else>-</span>
                  </template>
                </el-table-column>
              </el-table>
              <div v-if="subset.ports" style="margin-top: 10px">
                <strong>端口:</strong>
                <el-tag v-for="(port, idx) in subset.ports" :key="idx" style="margin-left: 5px" size="small">
                  {{ port.name || 'unnamed' }}: {{ port.port }}/{{ port.protocol }}
                </el-tag>
              </div>
            </div>
            <el-empty v-if="!endpoints.subsets || endpoints.subsets.length === 0" description="暂无 Endpoints" />
          </div>
          <el-empty v-else description="暂无 Endpoints" />
        </el-tab-pane>

        <!-- YAML -->
        <el-tab-pane label="YAML" name="yaml">
          <pre class="yaml-content">{{ formatYaml(service) }}</pre>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 编辑对话框 -->
    <el-dialog v-model="editDialogVisible" title="编辑 Service" width="70%" top="5vh">
      <el-form :model="editForm" label-width="120px">
        <el-form-item label="类型">
          <el-select v-model="editForm.type" style="width: 200px">
            <el-option label="ClusterIP" value="ClusterIP" />
            <el-option label="NodePort" value="NodePort" />
            <el-option label="LoadBalancer" value="LoadBalancer" />
            <el-option label="ExternalName" value="ExternalName" />
          </el-select>
        </el-form-item>

        <el-form-item label="Session Affinity">
          <el-select v-model="editForm.sessionAffinity" style="width: 200px">
            <el-option label="None" value="None" />
            <el-option label="ClientIP" value="ClientIP" />
          </el-select>
        </el-form-item>

        <el-divider content-position="left">端口配置</el-divider>
        
        <div v-for="(port, index) in editForm.ports" :key="index" style="margin-bottom: 15px; padding: 15px; border: 1px solid #dcdfe6; border-radius: 4px">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="名称">
                <el-input v-model="port.name" placeholder="端口名称" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="协议">
                <el-select v-model="port.protocol">
                  <el-option label="TCP" value="TCP" />
                  <el-option label="UDP" value="UDP" />
                  <el-option label="SCTP" value="SCTP" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="端口">
                <el-input-number v-model="port.port" :min="1" :max="65535" />
              </el-form-item>
            </el-col>
            <el-col :span="5">
              <el-form-item label="目标端口">
                <el-input v-model="port.targetPort" placeholder="数字或名称" />
              </el-form-item>
            </el-col>
            <el-col :span="4" v-if="editForm.type === 'NodePort' || editForm.type === 'LoadBalancer'">
              <el-form-item label="节点端口">
                <el-input-number v-model="port.nodePort" :min="30000" :max="32767" />
              </el-form-item>
            </el-col>
            <el-col :span="1">
              <el-button type="danger" :icon="Delete" circle @click="removePort(index)" />
            </el-col>
          </el-row>
        </div>

        <el-button @click="addPort" :icon="Plus">添加端口</el-button>
      </el-form>

      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate" :loading="updating">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Edit, Delete, Plus } from '@element-plus/icons-vue'
import { getService, updateService, deleteService as apiDeleteService } from '@/api/cluster'
import dayjs from 'dayjs'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const service = ref<any>(null)
const endpoints = ref<any>(null)
const activeTab = ref('info')
const loadingEndpoints = ref(false)
const editDialogVisible = ref(false)
const updating = ref(false)

const editForm = ref({
  type: 'ClusterIP',
  sessionAffinity: 'None',
  ports: [] as any[]
})

const namespace = route.params.namespace as string
const name = route.params.name as string

const formatDate = (date: string) => {
  return date ? dayjs(date).format('YYYY-MM-DD HH:mm:ss') : 'N/A'
}

const formatYaml = (obj: any) => {
  return JSON.stringify(obj, null, 2)
}

const loadDetail = async () => {
  loading.value = true
  try {
    service.value = await getService(namespace, name)
  } catch (error: any) {
    ElMessage.error('加载 Service 详情失败')
  } finally {
    loading.value = false
  }
}

const loadEndpoints = async () => {
  loadingEndpoints.value = true
  try {
    const response = await fetch(`/api/v1/namespaces/${namespace}/endpoints/${name}`)
    if (response.ok) {
      const data = await response.json()
      endpoints.value = data.data
    }
  } catch (error) {
    console.error('加载 Endpoints 失败:', error)
  } finally {
    loadingEndpoints.value = false
  }
}

const showEdit = () => {
  if (!service.value) return
  
  editForm.value = {
    type: service.value.spec.type,
    sessionAffinity: service.value.spec.sessionAffinity || 'None',
    ports: JSON.parse(JSON.stringify(service.value.spec.ports || []))
  }
  
  editDialogVisible.value = true
}

const addPort = () => {
  editForm.value.ports.push({
    name: '',
    protocol: 'TCP',
    port: 80,
    targetPort: '80'
  })
}

const removePort = (index: number) => {
  editForm.value.ports.splice(index, 1)
}

const handleUpdate = async () => {
  updating.value = true
  try {
    const updatedService = {
      ...service.value,
      spec: {
        ...service.value.spec,
        type: editForm.value.type,
        sessionAffinity: editForm.value.sessionAffinity,
        ports: editForm.value.ports
      }
    }
    
    await updateService(namespace, name, updatedService)
    ElMessage.success('更新成功')
    editDialogVisible.value = false
    loadDetail()
  } catch (error: any) {
    ElMessage.error('更新失败: ' + (error.response?.data?.message || error.message))
  } finally {
    updating.value = false
  }
}

const handleDelete = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要删除 Service ${name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiDeleteService(namespace, name)
    ElMessage.success('删除成功')
    goBack()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const goBack = () => {
  router.push('/network/services')
}

onMounted(() => {
  loadDetail()
  loadEndpoints()
})
</script>

<style scoped>
.service-detail-container {
  padding: 20px;
}

h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.yaml-content {
  background-color: #f5f7fa;
  padding: 15px;
  border-radius: 4px;
  overflow-x: auto;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
}
</style>

