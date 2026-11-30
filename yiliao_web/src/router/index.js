import { createRouter, createWebHistory } from 'vue-router'

// meta.public: 免登录；meta.roles: 允许访问的角色（admin/doctor/user），不填表示登录即可
const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { public: true, title: '登录' }
  },
  { path: '/', redirect: '/dashboard' },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('../views/Dashboard.vue'),
    meta: { title: '首页' }
  },
  {
    path: '/visits',
    name: 'Visits',
    component: () => import('../views/VisitManagement.vue'),
    meta: { title: '就诊管理' }
  },
  {
    path: '/departments',
    name: 'Departments',
    component: () => import('../views/DepartmentManagement.vue'),
    meta: { title: '科室管理' }
  },
  {
    path: '/doctors',
    name: 'Doctors',
    component: () => import('../views/DoctorManagement.vue'),
    meta: { title: '医生管理' }
  },
  {
    path: '/schedules',
    name: 'Schedules',
    component: () => import('../views/ScheduleManagement.vue'),
    meta: { title: '排班管理' }
  },
  {
    path: '/drugs',
    name: 'Drugs',
    component: () => import('../views/DrugManagement.vue'),
    meta: { title: '药品库存' }
  },
  {
    path: '/prescriptions',
    name: 'Prescriptions',
    component: () => import('../views/PrescriptionManagement.vue'),
    meta: { title: '处方管理' }
  },
  {
    path: '/prescriptions/create',
    name: 'PrescriptionCreate',
    component: () => import('../views/PrescriptionCreate.vue'),
    meta: { title: '开具处方', roles: ['admin', 'doctor'] }
  },
  {
    path: '/orders',
    name: 'Orders',
    component: () => import('../views/OrderManagement.vue'),
    meta: { title: '订单管理' }
  },
  {
    path: '/payments',
    name: 'Payments',
    component: () => import('../views/PaymentManagement.vue'),
    meta: { title: '支付管理' }
  },
  {
    path: '/lives',
    name: 'Lives',
    component: () => import('../views/LiveManagement.vue'),
    meta: { title: '健康直播' }
  },
  {
    path: '/users',
    name: 'Users',
    component: () => import('../views/UserManagement.vue'),
    meta: { title: '用户管理', roles: ['admin'] }
  },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 全局前置守卫：未登录跳转登录页，无权限跳转首页
router.beforeEach((to) => {
  const token = localStorage.getItem('token')

  if (!to.meta.public && !token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (to.path === '/login' && token) {
    return { path: '/dashboard' }
  }

  if (to.meta.roles && token) {
    const roleName = JSON.parse(localStorage.getItem('user') || '{}')?.roleName
    if (!to.meta.roles.includes(roleName)) {
      return { path: '/dashboard' }
    }
  }

  return true
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} - 智慧医疗管理平台` : '智慧医疗管理平台'
})

export default router
