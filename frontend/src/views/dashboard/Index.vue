<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6" v-for="item in stats" :key="item.title">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" :style="{ background: item.color }">
              <el-icon :size="30"><component :is="item.icon" /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ item.value }}</div>
              <div class="stat-title">{{ item.title }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>Pod 状态分布</span>
          </template>
          <v-chart class="chart" :option="podStatusOption" />
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>节点资源使用</span>
          </template>
          <v-chart class="chart" :option="nodeResourceOption" />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <span>命名空间资源统计</span>
          </template>
          <el-table :data="namespaceResources" style="width: 100%">
            <el-table-column prop="namespace" label="命名空间" />
            <el-table-column prop="pods" label="Pods" />
            <el-table-column prop="deployments" label="Deployments" />
            <el-table-column prop="services" label="Services" />
            <el-table-column prop="configmaps" label="ConfigMaps" />
            <el-table-column prop="secrets" label="Secrets" />
            <el-table-column prop="createdAt" label="创建时间">
              <template #default="{ row }">
                {{ formatDate(row.createdAt) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { PieChart, BarChart } from 'echarts/charts'
import { TitleComponent, TooltipComponent, LegendComponent, GridComponent } from 'echarts/components'
import { getDashboardOverview, getResourceUsage, getPodStatus, getNamespaceResources } from '@/api/dashboard'
import dayjs from 'dayjs'

use([
  CanvasRenderer,
  PieChart,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

const stats = ref([
  { title: '节点', value: 0, icon: 'Cpu', color: '#1890ff' },
  { title: 'Pods', value: 0, icon: 'Box', color: '#52c41a' },
  { title: 'Deployments', value: 0, icon: 'Folder', color: '#fa8c16' },
  { title: '服务', value: 0, icon: 'Connection', color: '#722ed1' }
])

const podStatusOption = ref({
  tooltip: {
    trigger: 'item'
  },
  legend: {
    bottom: '5%',
    left: 'center'
  },
  series: [
    {
      name: 'Pod 状态',
      type: 'pie',
      radius: ['40%', '70%'],
      avoidLabelOverlap: false,
      itemStyle: {
        borderRadius: 10,
        borderColor: '#fff',
        borderWidth: 2
      },
      label: {
        show: false,
        position: 'center'
      },
      emphasis: {
        label: {
          show: true,
          fontSize: 20,
          fontWeight: 'bold'
        }
      },
      labelLine: {
        show: false
      },
      data: []
    }
  ]
})

const nodeResourceOption = ref({
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'shadow'
    }
  },
  legend: {
    data: ['CPU (cores)', 'Memory (GB)']
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '3%',
    containLabel: true
  },
  xAxis: {
    type: 'category',
    data: []
  },
  yAxis: {
    type: 'value'
  },
  series: [
    {
      name: 'CPU (cores)',
      type: 'bar',
      data: []
    },
    {
      name: 'Memory (GB)',
      type: 'bar',
      data: []
    }
  ]
})

const namespaceResources = ref([])

const formatDate = (date: string) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const loadData = async () => {
  try {
    // 加载概览数据
    const overview = await getDashboardOverview()
    stats.value[0].value = overview.nodes.total
    stats.value[1].value = overview.pods.total
    stats.value[2].value = overview.deployments
    stats.value[3].value = overview.services

    // 加载 Pod 状态
    const podStatus = await getPodStatus()
    podStatusOption.value.series[0].data = Object.entries(podStatus.statusCount).map(([key, value]) => ({
      name: key,
      value: value
    }))

    // 加载节点资源
    const resourceUsage = await getResourceUsage()
    const nodes = resourceUsage.nodes || []
    nodeResourceOption.value.xAxis.data = nodes.map((n: any) => n.name)
    nodeResourceOption.value.series[0].data = nodes.map((n: any) => 
      (n.allocatable.cpu / 1000).toFixed(2)
    )
    nodeResourceOption.value.series[1].data = nodes.map((n: any) => 
      (n.allocatable.memory / 1024 / 1024 / 1024).toFixed(2)
    )

    // 加载命名空间资源
    namespaceResources.value = await getNamespaceResources()
  } catch (error) {
    console.error('Failed to load dashboard data:', error)
  }
}

onMounted(() => {
  loadData()
  // 定时刷新
  setInterval(loadData, 30000)
})
</script>

<style scoped>
.dashboard {
  width: 100%;
}

.stat-card {
  cursor: pointer;
  transition: all 0.3s;
}

.stat-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 20px;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #333;
}

.stat-title {
  font-size: 14px;
  color: #999;
  margin-top: 5px;
}

.chart {
  height: 350px;
  width: 100%;
}
</style>

