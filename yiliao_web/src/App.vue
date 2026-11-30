<template>
  <!-- 登录页不显示后台布局 -->
  <router-view v-if="isPublicPage" />

  <el-container v-else class="app-container">
    <el-aside width="220px" class="sidebar">
      <div class="logo">
        <el-icon :size="24"><FirstAidKit /></el-icon>
        <span>智慧医疗平台</span>
      </div>

      <el-menu
        :default-active="activeMenu"
        router
        background-color="#001529"
        text-color="#bfcbd9"
        active-text-color="#409eff"
        class="sidebar-menu"
      >
        <el-menu-item v-for="item in visibleMenus" :key="item.path" :index="item.path">
          <el-icon><component :is="item.icon" /></el-icon>
          <span>{{ item.title }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="topbar">
        <div class="page-title">{{ route.meta.title || '' }}</div>

        <el-dropdown @command="handleCommand">
          <span class="user-info">
            <el-avatar :size="30" class="avatar">{{ displayName.charAt(0) }}</el-avatar>
            <span class="username">{{ displayName }}</span>
            <el-tag size="small" :type="roleTagType">{{ roleLabel }}</el-tag>
            <el-icon><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>

      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowDown,
  Box,
  Calendar,
  Clock,
  Document,
  FirstAidKit,
  Money,
  OfficeBuilding,
  Odometer,
  Tickets,
  User,
  VideoCamera
} from '@element-plus/icons-vue'
import { useAuthStore } from './stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isPublicPage = computed(() => Boolean(route.meta.public))
const activeMenu = computed(() => route.path)

const displayName = computed(() => authStore.displayName)
const roleName = computed(() => authStore.roleName)

const roleLabel = computed(() => {
  const labels = { admin: '管理员', doctor: '医生', user: '用户' }
  return labels[roleName.value] || '访客'
})

const roleTagType = computed(() => {
  const types = { admin: 'danger', doctor: 'success', user: 'info' }
  return types[roleName.value] || 'info'
})

// 菜单配置，roles 为空表示所有登录用户可见
const menus = [
  { path: '/dashboard', title: '首页', icon: Odometer },
  { path: '/visits', title: '就诊管理', icon: Calendar },
  { path: '/departments', title: '科室管理', icon: OfficeBuilding },
  { path: '/doctors', title: '医生管理', icon: User },
  { path: '/schedules', title: '排班管理', icon: Clock },
  { path: '/drugs', title: '药品库存', icon: Box },
  { path: '/prescriptions/create', title: '开具处方', icon: Document, roles: ['admin', 'doctor'] },
  { path: '/prescriptions', title: '处方管理', icon: Document },
  { path: '/orders', title: '订单管理', icon: Tickets },
  { path: '/payments', title: '支付管理', icon: Money },
  { path: '/lives', title: '健康直播', icon: VideoCamera },
  { path: '/users', title: '用户管理', icon: User, roles: ['admin'] }
]

const visibleMenus = computed(() =>
  menus.filter((item) => !item.roles || item.roles.includes(roleName.value))
)

const handleCommand = (command) => {
  if (command === 'logout') {
    authStore.logout()
    ElMessage.success('已退出登录')
    router.replace('/login')
  }
}

onMounted(() => {
  // 已登录但本地没有用户信息时，回填一次资料
  if (authStore.isLoggedIn && !authStore.user) {
    authStore.refreshProfile().catch(() => {})
  }
})
</script>

<style scoped>
.app-container {
  height: 100vh;
}

.sidebar {
  background-color: #001529;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 1px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.sidebar-menu {
  border-right: none;
  flex: 1;
}

.topbar {
  height: 60px;
  background: #fff;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  outline: none;
}

.avatar {
  background-color: #1890ff;
}

.username {
  font-size: 14px;
  color: #303133;
}

.main-content {
  background: #f0f2f5;
  padding: 20px;
  overflow-y: auto;
}
</style>
