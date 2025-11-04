<template>
  <el-container class="layout-container">
    <el-aside :width="isCollapse ? '64px' : '220px'" class="sidebar">
      <div class="logo">
        <h2 v-show="!isCollapse">KubeVision</h2>
        <h2 v-show="isCollapse" style="font-size: 20px">KV</h2>
        <span class="version" v-show="!isCollapse">v1.0.0</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        class="sidebar-menu"
        :router="true"
        :collapse="isCollapse"
        :collapse-transition="true"
        background-color="#001529"
        text-color="#ffffff"
        active-text-color="#1890ff"
      >
        <template v-for="route in menuRoutes" :key="route.path">
          <el-sub-menu v-if="route.children && route.children.length > 0" :index="route.path">
            <template #title>
              <el-icon><component :is="route.meta?.icon" /></el-icon>
              <span>{{ route.meta?.title }}</span>
            </template>
            <el-menu-item
              v-for="child in route.children.filter((c: any) => !c.meta?.hidden)"
              :key="child.path"
              :index="child.path"
            >
              {{ child.meta?.title }}
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-else :index="route.path">
            <el-icon><component :is="route.meta?.icon" /></el-icon>
            <span>{{ route.meta?.title }}</span>
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-button 
            :icon="isCollapse ? Expand : Fold" 
            @click="toggleCollapse" 
            text 
            style="margin-right: 20px"
          />
          <el-breadcrumb separator="/">
            <el-breadcrumb-item v-for="item in breadcrumbs" :key="item.path" :to="item.path">
              {{ item.title }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="header-right">
          <el-dropdown>
            <span class="el-dropdown-link">
              <el-icon><User /></el-icon>
              管理员
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item>个人设置</el-dropdown-item>
                <el-dropdown-item divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Expand, Fold, User } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()

const isCollapse = ref(false)

const toggleCollapse = () => {
  isCollapse.value = !isCollapse.value
}

const activeMenu = computed(() => route.path)

const menuRoutes = computed(() => {
  return router.options.routes[0].children?.filter(r => r.meta?.title && !r.meta?.hidden) || []
})

const breadcrumbs = computed(() => {
  const matched = route.matched.filter(r => r.meta?.title)
  return matched.map(r => ({
    path: r.path,
    title: r.meta?.title
  }))
})
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.sidebar {
  background-color: #001529;
  overflow-y: auto;
  transition: width 0.3s ease;
}

.logo {
  padding: 20px;
  text-align: center;
  color: #fff;
  border-bottom: 1px solid #1a2942;
}

.logo h2 {
  margin: 0;
  font-size: 24px;
  font-weight: bold;
}

.logo .version {
  font-size: 12px;
  color: #8c8c8c;
}

.sidebar-menu {
  border-right: none;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
  padding: 0 20px;
}

.header-right {
  display: flex;
  align-items: center;
}

.el-dropdown-link {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 5px;
}

.main-content {
  background: #f0f2f5;
  padding: 20px;
  overflow-y: auto;
}

:deep(.el-menu) {
  border-right: none;
}

:deep(.el-sub-menu__title) {
  color: #ffffff !important;
  transition: all 0.3s ease;
}

:deep(.el-sub-menu__title:hover) {
  background-color: #1a2942 !important;
}

/* 子菜单过渡动画 */
:deep(.el-menu--inline) {
  background-color: #000c17 !important;
}

:deep(.el-menu-item) {
  transition: all 0.3s ease;
}

:deep(.el-menu-item:hover) {
  background-color: #1a2942 !important;
}

/* 折叠/展开动画 */
:deep(.el-sub-menu .el-menu) {
  transition: height 0.3s ease, opacity 0.3s ease;
}

/* 箭头旋转动画 */
:deep(.el-sub-menu__icon-arrow) {
  transition: transform 0.3s ease;
}

:deep(.is-opened > .el-sub-menu__title .el-sub-menu__icon-arrow) {
  transform: rotate(180deg);
}

/* 激活状态 */
:deep(.el-menu-item.is-active) {
  background-color: #1890ff !important;
  font-weight: 600;
}

/* 滚动条样式 */
.sidebar::-webkit-scrollbar {
  width: 6px;
}

.sidebar::-webkit-scrollbar-thumb {
  background-color: rgba(255, 255, 255, 0.2);
  border-radius: 3px;
}

.sidebar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(255, 255, 255, 0.3);
}

.sidebar::-webkit-scrollbar-track {
  background-color: transparent;
}
</style>

