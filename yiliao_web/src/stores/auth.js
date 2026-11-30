import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { userAPI } from '../api/user'

const TOKEN_KEY = 'token'
const USER_KEY = 'user'

function readCachedUser() {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY) || 'null')
  } catch (e) {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref(readCachedUser())

  const isLoggedIn = computed(() => Boolean(token.value))
  const roleName = computed(() => user.value?.roleName || '')
  const displayName = computed(() => user.value?.realName || user.value?.username || '未登录')

  // 登录并持久化令牌
  async function login(form) {
    const res = await userAPI.login(form)
    const payload = res.data || {}
    if (!payload.token) {
      throw new Error('登录响应异常，请稍后重试')
    }

    token.value = payload.token
    user.value = payload.user || null
    localStorage.setItem(TOKEN_KEY, payload.token)
    localStorage.setItem(USER_KEY, JSON.stringify(payload.user || null))

    return payload.user
  }

  // 刷新当前用户信息（角色或资料变更后调用）
  async function refreshProfile() {
    const res = await userAPI.getProfile()
    user.value = res.data
    localStorage.setItem(USER_KEY, JSON.stringify(res.data))
    return res.data
  }

  // 退出登录
  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  return { token, user, isLoggedIn, roleName, displayName, login, logout, refreshProfile }
})
