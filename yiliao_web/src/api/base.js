import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router'

// 统一请求实例：所有接口经由网关 /api/v1
const apiClient = axios.create({
  baseURL: '/api/v1',
  timeout: 15000
})

// 请求拦截器：自动携带 JWT
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器：统一解包 { code, message, data, traceId }
apiClient.interceptors.response.use(
  (response) => {
    const body = response.data

    // 兼容历史服务返回 code=200 的成功响应
    if (body && typeof body.code === 'number' && body.code !== 0 && body.code !== 200) {
      return Promise.reject(new Error(body.message || '请求处理失败'))
    }

    return body
  },
  (error) => {
    const status = error.response?.status
    const message = error.response?.data?.message || error.message || '网络异常，请稍后重试'

    if (status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      if (router.currentRoute.value.path !== '/login') {
        ElMessage.error('登录已过期，请重新登录')
        router.replace({
          path: '/login',
          query: { redirect: router.currentRoute.value.fullPath }
        })
      }
      return Promise.reject(new Error(message))
    }

    return Promise.reject(new Error(message))
  }
)

export default apiClient
