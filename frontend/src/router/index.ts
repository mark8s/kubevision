import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import Layout from '@/layout/Index.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: '/dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/Index.vue'),
        meta: { title: '仪表板', icon: 'DataAnalysis' }
      },
      {
        path: '/workloads',
        name: 'Workloads',
        meta: { title: '工作负载', icon: 'Box' },
        children: [
          {
            path: '/workloads/pods',
            name: 'Pods',
            component: () => import('@/views/workloads/Pods.vue'),
            meta: { title: 'Pods', icon: 'Box' }
          },
          {
            path: '/workloads/deployments',
            name: 'Deployments',
            component: () => import('@/views/workloads/Deployments.vue'),
            meta: { title: 'Deployments', icon: 'Box' }
          },
          {
            path: '/workloads/statefulsets',
            name: 'StatefulSets',
            component: () => import('@/views/workloads/StatefulSets.vue'),
            meta: { title: 'StatefulSets', icon: 'Box' }
          },
          {
            path: '/workloads/daemonsets',
            name: 'DaemonSets',
            component: () => import('@/views/workloads/DaemonSets.vue'),
            meta: { title: 'DaemonSets', icon: 'Box' }
          }
        ]
      },
      {
        path: '/workloads/pods/:namespace/:name',
        name: 'PodDetail',
        component: () => import('@/views/workloads/PodDetail.vue'),
        meta: { title: 'Pod 详情', hidden: true }
      },
      {
        path: '/workloads/deployments/:namespace/:name',
        name: 'DeploymentDetail',
        component: () => import('@/views/workloads/DeploymentDetail.vue'),
        meta: { title: 'Deployment 详情', hidden: true }
      },
      {
        path: '/network',
        name: 'Network',
        meta: { title: '网络', icon: 'Connection' },
        children: [
          {
            path: '/network/services',
            name: 'Services',
            component: () => import('@/views/network/Services.vue'),
            meta: { title: 'Services', icon: 'Connection' }
          }
        ]
      },
      {
        path: '/network/services/:namespace/:name',
        name: 'ServiceDetail',
        component: () => import('@/views/network/ServiceDetail.vue'),
        meta: { title: 'Service 详情', hidden: true }
      },
      {
        path: '/config',
        name: 'Config',
        meta: { title: '配置', icon: 'Setting' },
        children: [
          {
            path: '/config/configmaps',
            name: 'ConfigMaps',
            component: () => import('@/views/config/ConfigMaps.vue'),
            meta: { title: 'ConfigMaps', icon: 'Document' }
          },
          {
            path: '/config/secrets',
            name: 'Secrets',
            component: () => import('@/views/config/Secrets.vue'),
            meta: { title: 'Secrets', icon: 'Lock' }
          }
        ]
      },
      {
        path: '/cluster',
        name: 'Cluster',
        meta: { title: '集群', icon: 'Cpu' },
        children: [
          {
            path: '/cluster/nodes',
            name: 'Nodes',
            component: () => import('@/views/cluster/Nodes.vue'),
            meta: { title: '节点', icon: 'Cpu' }
          },
          {
            path: '/cluster/namespaces',
            name: 'Namespaces',
            component: () => import('@/views/cluster/Namespaces.vue'),
            meta: { title: '命名空间', icon: 'Folder' }
          }
        ]
      },
      {
        path: '/monitoring',
        name: 'Monitoring',
        component: () => import('@/views/monitoring/Index.vue'),
        meta: { title: '监控告警', icon: 'Monitor' }
      },
      {
        path: '/appstore',
        name: 'AppStore',
        component: () => import('@/views/appstore/Index.vue'),
        meta: { title: '应用商店', icon: 'ShoppingCart' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router

