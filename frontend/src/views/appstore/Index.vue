<template>
  <div class="appstore-container">
    <el-tabs v-model="activeTab" type="border-card">
      <!-- 应用商店 -->
      <el-tab-pane label="应用商店" name="store">
        <div class="tab-header">
          <el-input 
            v-model="searchKeyword" 
            placeholder="搜索应用" 
            style="width: 300px; margin-right: 10px"
            @keyup.enter="searchCharts">
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" @click="searchCharts" :icon="Search">搜索</el-button>
          <el-button type="primary" @click="loadCharts(true)" :icon="Refresh">强制刷新</el-button>
        </div>

        <!-- 骨架屏 -->
        <el-row :gutter="20" style="margin-top: 20px" v-if="!charts.length">
          <el-col :span="6" v-for="i in 8" :key="i">
            <el-skeleton animated>
              <template #template>
                <el-card class="chart-card">
                  <el-skeleton-item variant="image" style="width: 56px; height: 56px; border-radius: 12px;" />
                  <el-skeleton-item variant="h3" style="width: 60%; margin-top: 12px;" />
                  <el-skeleton-item variant="text" style="margin-top: 8px;" />
                  <el-skeleton-item variant="text" style="margin-top: 8px;" />
                </el-card>
              </template>
            </el-skeleton>
          </el-col>
        </el-row>

        <el-row :gutter="20" style="margin-top: 20px" v-else>
          <el-col :span="6" v-for="chart in charts" :key="chart.name">
            <el-card class="chart-card" shadow="hover" @click="showChartDetail(chart)">
              <div class="chart-header">
                <div class="chart-icon" v-if="chart.icon">
                  <img :src="chart.icon" :alt="chart.name" @error="handleImageError" />
                </div>
                <div class="chart-icon gradient-icon" v-else>
                  <el-icon :size="35"><Box /></el-icon>
                </div>
                <div class="chart-info">
                  <div class="chart-name" :title="chart.name">{{ getChartShortName(chart.name) }}</div>
                  <div class="chart-version">
                    <el-tag size="small" type="info">v{{ chart.version }}</el-tag>
                  </div>
                </div>
              </div>
              <div class="chart-description" :title="chart.description">
                {{ chart.description || '暂无描述' }}
              </div>
              <div class="chart-meta">
                <span class="meta-item" v-if="chart.app_version">
                  <el-icon><Cpu /></el-icon>
                  {{ chart.app_version }}
                </span>
              </div>
              <div class="chart-footer">
                <el-button type="primary" size="small" @click.stop="showInstallDialog(chart)">
                  <el-icon><Download /></el-icon>
                  安装
                </el-button>
                <el-button size="small" @click.stop="showChartDetail(chart)">
                  <el-icon><View /></el-icon>
                  详情
                </el-button>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </el-tab-pane>

      <!-- 已安装应用 -->
      <el-tab-pane label="已安装应用" name="releases">
        <div class="tab-header">
          <el-select v-model="selectedNamespace" @change="loadReleases" placeholder="选择命名空间" style="width: 200px; margin-right: 10px">
            <el-option label="所有命名空间" value="" />
            <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
          </el-select>
          <el-button type="primary" @click="loadReleases" :icon="Refresh">刷新</el-button>
        </div>

        <el-table :data="releases" style="width: 100%; margin-top: 20px" v-loading="loadingReleases">
          <el-table-column prop="name" label="名称" min-width="150" />
          <el-table-column prop="namespace" label="命名空间" width="150" />
          <el-table-column prop="chart" label="Chart" min-width="200" />
          <el-table-column prop="revision" label="版本" width="100" />
          <el-table-column label="状态" width="120">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="更新时间" width="180">
            <template #default="{ row }">
              {{ formatDate(row.updated) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="250" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="upgradeRelease(row)" :icon="Upload">升级</el-button>
              <el-button size="small" type="danger" @click="uninstallRelease(row)" :icon="Delete">卸载</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 仓库管理 -->
      <el-tab-pane label="仓库管理" name="repos">
        <div class="tab-header">
          <el-button type="primary" @click="showAddRepoDialog" :icon="Plus">添加仓库</el-button>
          <el-button type="primary" @click="updateRepos" :icon="Refresh">更新仓库</el-button>
        </div>

        <el-table :data="repos" style="width: 100%; margin-top: 20px" v-loading="loadingRepos">
          <el-table-column prop="name" label="名称" width="200" />
          <el-table-column prop="url" label="URL" min-width="300" />
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="{ row }">
              <el-button size="small" type="danger" @click="deleteRepo(row)" :icon="Delete">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <!-- Chart 详情对话框 -->
    <el-dialog v-model="chartDetailVisible" :title="currentChart?.name" width="800px" class="chart-detail-dialog">
      <div v-if="currentChart" class="chart-detail">
        <el-row :gutter="20">
          <el-col :span="6">
            <div class="detail-icon" v-if="currentChart.icon">
              <img :src="currentChart.icon" :alt="currentChart.name" />
            </div>
            <div class="detail-icon gradient-icon" v-else>
              <el-icon :size="80"><Box /></el-icon>
            </div>
          </el-col>
          <el-col :span="18">
            <h2>{{ getChartShortName(currentChart.name) }}</h2>
            <div class="detail-tags">
              <el-tag type="primary">v{{ currentChart.version }}</el-tag>
              <el-tag type="success" v-if="currentChart.app_version">App v{{ currentChart.app_version }}</el-tag>
            </div>
            <p class="detail-description">{{ currentChart.description || '暂无描述' }}</p>
          </el-col>
        </el-row>
        
        <el-divider />
        
        <el-descriptions :column="2" border>
          <el-descriptions-item label="Chart 名称">{{ currentChart.name }}</el-descriptions-item>
          <el-descriptions-item label="Chart 版本">{{ currentChart.version }}</el-descriptions-item>
          <el-descriptions-item label="应用版本" v-if="currentChart.app_version">
            {{ currentChart.app_version }}
          </el-descriptions-item>
        </el-descriptions>
      </div>
      
      <template #footer>
        <el-button @click="chartDetailVisible = false">关闭</el-button>
        <el-button type="primary" @click="installFromDetail">
          <el-icon><Download /></el-icon>
          安装此应用
        </el-button>
      </template>
    </el-dialog>

    <!-- 安装应用对话框 -->
    <el-dialog v-model="installDialogVisible" title="安装应用" width="600px">
      <el-form :model="installForm" label-width="100px">
        <el-form-item label="应用名称" required>
          <el-input v-model="installForm.name" placeholder="请输入应用名称" />
        </el-form-item>
        <el-form-item label="命名空间" required>
          <el-select v-model="installForm.namespace" placeholder="选择命名空间" style="width: 100%">
            <el-option v-for="ns in namespaces" :key="ns.metadata.name" :label="ns.metadata.name" :value="ns.metadata.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="仓库" required>
          <el-input v-model="installForm.repo" placeholder="例如: bitnami" />
        </el-form-item>
        <el-form-item label="Chart" required>
          <el-input v-model="installForm.chart" placeholder="例如: nginx" />
        </el-form-item>
        <el-form-item label="版本">
          <el-input v-model="installForm.version" placeholder="留空使用最新版本" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="installDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmInstall" :loading="installing">安装</el-button>
      </template>
    </el-dialog>

    <!-- 添加仓库对话框 -->
    <el-dialog v-model="addRepoDialogVisible" title="添加 Helm 仓库" width="500px">
      <el-form :model="repoForm" label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="repoForm.name" placeholder="例如: bitnami" />
        </el-form-item>
        <el-form-item label="URL" required>
          <el-input v-model="repoForm.url" placeholder="例如: https://charts.bitnami.com/bitnami" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addRepoDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAddRepo">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus, Delete, Search, Upload, Box, Download, View, Cpu } from '@element-plus/icons-vue'
import {
  listCharts,
  listReleases,
  installRelease,
  uninstallRelease as apiUninstallRelease,
  listHelmRepos,
  addHelmRepo,
  deleteHelmRepo,
  updateHelmRepos
} from '@/api/appstore'
import { listNamespaces } from '@/api/cluster'
import { cache } from '@/utils/cache'
import dayjs from 'dayjs'

const activeTab = ref('store')
const searchKeyword = ref('')
const loadingReleases = ref(false)
const loadingRepos = ref(false)
const charts = ref<any[]>([])
const releases = ref<any[]>([])
const repos = ref<any[]>([])
const namespaces = ref<any[]>([])
const selectedNamespace = ref('')
const installDialogVisible = ref(false)
const addRepoDialogVisible = ref(false)
const chartDetailVisible = ref(false)
const installing = ref(false)
const currentChart = ref<any>(null)

const installForm = ref({
  name: '',
  namespace: '',
  chart: '',
  repo: '',
  version: ''
})

const repoForm = ref({
  name: '',
  url: ''
})

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const getStatusType = (status: string) => {
  const types: Record<string, string> = {
    deployed: 'success',
    failed: 'danger',
    pending: 'warning',
    'pending-install': 'warning',
    'pending-upgrade': 'warning'
  }
  return types[status] || 'info'
}

const loadCharts = async (forceRefresh = false) => {
  const cacheKey = 'appstore_charts_all'
  
  // 先检查缓存
  if (!forceRefresh) {
    const cached = cache.get(cacheKey)
    if (cached) {
      charts.value = cached
      console.log('从缓存加载应用列表', cached.length, '个应用')
      return
    }
  }

  try {
    const loading = ElMessage({
      message: '正在加载应用列表...',
      type: 'info',
      duration: 0
    })
    
    const result = await listCharts()
    charts.value = result || []
    
    // 存入缓存（10分钟）
    cache.set(cacheKey, charts.value, 10 * 60 * 1000)
    console.log('已缓存应用列表', charts.value.length, '个应用')
    
    loading.close()
  } catch (error) {
    ElMessage.error('加载应用列表失败')
  }
}

const searchCharts = async () => {
  const cacheKey = `appstore_charts_${searchKeyword.value}`
  
  // 检查缓存
  const cached = cache.get(cacheKey)
  if (cached) {
    charts.value = cached
    console.log('从缓存加载搜索结果', cached.length, '个应用')
    return
  }

  try {
    const loading = ElMessage({
      message: '正在搜索...',
      type: 'info',
      duration: 0
    })
    
    const result = await listCharts({ keyword: searchKeyword.value })
    charts.value = result || []
    
    // 存入缓存（10分钟）
    cache.set(cacheKey, charts.value, 10 * 60 * 1000)
    
    loading.close()
  } catch (error) {
    ElMessage.error('搜索失败')
  }
}

const loadReleases = async () => {
  loadingReleases.value = true
  try {
    releases.value = await listReleases(selectedNamespace.value)
  } catch (error) {
    ElMessage.error('加载已安装应用失败')
  } finally {
    loadingReleases.value = false
  }
}

const loadRepos = async () => {
  loadingRepos.value = true
  try {
    repos.value = await listHelmRepos()
  } catch (error) {
    ElMessage.error('加载仓库列表失败')
  } finally {
    loadingRepos.value = false
  }
}

const loadNamespaces = async () => {
  try {
    namespaces.value = await listNamespaces()
  } catch (error) {
    console.error('加载命名空间失败:', error)
  }
}

const getChartShortName = (fullName: string) => {
  const parts = fullName.split('/')
  return parts[parts.length - 1]
}

const handleImageError = (e: any) => {
  e.target.style.display = 'none'
}

const showChartDetail = (chart: any) => {
  currentChart.value = chart
  chartDetailVisible.value = true
}

const installFromDetail = () => {
  if (currentChart.value) {
    chartDetailVisible.value = false
    showInstallDialog(currentChart.value)
  }
}

const showInstallDialog = (chart: any) => {
  const parts = chart.name.split('/')
  installForm.value = {
    name: parts[1] || chart.name,
    namespace: 'default',
    chart: parts[1] || chart.name,
    repo: parts[0] || '',
    version: chart.version || ''
  }
  installDialogVisible.value = true
}

const confirmInstall = async () => {
  if (!installForm.value.name || !installForm.value.namespace || !installForm.value.repo || !installForm.value.chart) {
    ElMessage.warning('请填写完整信息')
    return
  }

  installing.value = true
  try {
    console.log('安装参数:', installForm.value)
    await installRelease(installForm.value)
    ElMessage.success('安装成功')
    installDialogVisible.value = false
    loadReleases()
  } catch (error: any) {
    console.error('安装失败:', error)
    const errorMsg = error?.response?.data?.message || error?.message || '安装失败'
    ElMessage.error(errorMsg)
  } finally {
    installing.value = false
  }
}

const upgradeRelease = (release: any) => {
  ElMessage.info('升级功能开发中...')
}

const uninstallRelease = async (release: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要卸载应用 ${release.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await apiUninstallRelease(release.namespace, release.name)
    ElMessage.success('卸载成功')
    loadReleases()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('卸载失败')
    }
  }
}

const showAddRepoDialog = () => {
  repoForm.value = { name: '', url: '' }
  addRepoDialogVisible.value = true
}

const confirmAddRepo = async () => {
  if (!repoForm.value.name || !repoForm.value.url) {
    ElMessage.warning('请填写完整信息')
    return
  }

  const loading = ElMessage({
    message: '正在添加仓库，下载索引文件中...',
    type: 'info',
    duration: 0,  // 不自动关闭
    showClose: true
  })

  try {
    await addHelmRepo(repoForm.value)
    loading.close()
    ElMessage.success('添加成功')
    addRepoDialogVisible.value = false
    
    // 清除缓存
    cache.clear()
    
    loadRepos()
    loadCharts(true)  // 强制刷新
  } catch (error: any) {
    loading.close()
    let errorMsg = '添加失败'
    if (error?.code === 'ECONNABORTED') {
      errorMsg = '请求超时，可能是网络问题或仓库索引文件太大'
    } else if (error?.response?.data?.message) {
      errorMsg = error.response.data.message
    } else if (error?.message) {
      errorMsg = error.message
    }
    ElMessage.error(errorMsg)
    console.error('添加仓库失败:', error)
  }
}

const deleteRepo = async (repo: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除仓库 ${repo.name} 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await deleteHelmRepo(repo.name)
    ElMessage.success('删除成功')
    loadRepos()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const updateRepos = async () => {
  try {
    await updateHelmRepos()
    ElMessage.success('更新成功')
    loadCharts()
  } catch (error) {
    ElMessage.error('更新失败')
  }
}

onMounted(() => {
  loadCharts()
  loadReleases()
  loadRepos()
  loadNamespaces()
})
</script>

<style scoped>
.appstore-container {
  width: 100%;
}

.tab-header {
  display: flex;
  gap: 10px;
  margin-bottom: 10px;
}

.chart-card {
  margin-bottom: 20px;
  cursor: pointer;
  transition: all 0.3s;
  border-radius: 12px;
  overflow: hidden;
}

.chart-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.chart-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 12px;
}

.chart-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  background: #f5f7fa;
}

.chart-icon img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.gradient-icon {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.chart-info {
  flex: 1;
  min-width: 0;
}

.chart-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chart-version {
  display: flex;
  gap: 6px;
}

.chart-description {
  font-size: 13px;
  color: #606266;
  line-height: 1.6;
  margin-bottom: 12px;
  min-height: 42px;
  max-height: 42px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

.chart-meta {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
  padding-top: 8px;
  border-top: 1px solid #f0f0f0;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #909399;
}

.chart-footer {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.chart-footer .el-button {
  flex: 1;
}

/* 详情对话框样式 */
.chart-detail-dialog .chart-detail {
  padding: 10px;
}

.detail-icon {
  width: 120px;
  height: 120px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: #f5f7fa;
  margin: 0 auto;
}

.detail-icon img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.detail-icon.gradient-icon {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.chart-detail h2 {
  margin: 0 0 12px 0;
  font-size: 24px;
  color: #303133;
}

.detail-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.detail-description {
  font-size: 14px;
  color: #606266;
  line-height: 1.6;
  margin: 0;
}
</style>

