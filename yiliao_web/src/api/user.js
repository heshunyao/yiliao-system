import apiClient from './base'

export const userAPI = {
  // 认证
  login(data) {
    return apiClient.post('/auth/login', data)
  },
  register(data) {
    return apiClient.post('/auth/register', data)
  },

  // 个人资料
  getProfile() {
    return apiClient.get('/users/profile')
  },
  updateProfile(data) {
    return apiClient.put('/users/profile', data)
  },
  changePassword(data) {
    return apiClient.post('/users/change-password', data)
  },

  // 用户管理（管理员）
  listUsers(params) {
    return apiClient.get('/users', { params })
  },
  getUserById(id) {
    return apiClient.get(`/users/${id}`)
  },
  createUser(data) {
    return apiClient.post('/users', data)
  },
  updateUser(id, data) {
    return apiClient.put(`/users/${id}`, data)
  },
  updateUserStatus(id, status) {
    return apiClient.put(`/users/${id}/status`, { status })
  },
  deleteUser(id) {
    return apiClient.delete(`/users/${id}`)
  }
}
