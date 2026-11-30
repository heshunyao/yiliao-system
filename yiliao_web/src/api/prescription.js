import apiClient from './base'

export const prescriptionAPI = {
  // 分页获取处方列表
  listPrescriptions(params) {
    return apiClient.get('/prescriptions', { params })
  },

  // 获取处方详情（多表嵌套预加载：处方 -> 处方明细 -> 药品）
  getPrescriptionDetail(id) {
    return apiClient.get(`/prescriptions/${id}/detail`)
  },

  // 根据ID获取处方
  getPrescriptionById(id) {
    return apiClient.get(`/prescriptions/${id}`)
  },

  // 开具处方
  createPrescription(data) {
    return apiClient.post('/prescriptions', data)
  }
}
