import apiClient from './base'

export const liveAPI = {
  // 分页获取直播列表（公开）
  listLives(params) {
    return apiClient.get('/lives', { params })
  },

  // 直播统计
  getStats() {
    return apiClient.get('/lives/stats')
  },

  // 直播详情（公开）
  getLive(id) {
    return apiClient.get(`/lives/${id}`)
  },

  // 播放信息（公开）
  getPlayInfo(id) {
    return apiClient.get(`/lives/${id}/play`)
  },

  // 创建直播（医生/管理员）
  createLive(data) {
    return apiClient.post('/lives', data)
  },

  // 更新直播（医生/管理员）
  updateLive(id, data) {
    return apiClient.put(`/lives/${id}`, data)
  },

  // 开播，返回推流地址（医生/管理员）
  startLive(id) {
    return apiClient.post(`/lives/${id}/start`)
  },

  // 下播（医生/管理员）
  stopLive(id) {
    return apiClient.post(`/lives/${id}/stop`)
  },

  // 删除直播（医生/管理员）
  deleteLive(id) {
    return apiClient.delete(`/lives/${id}`)
  }
}
