import apiClient from './base'

export const visitAPI = {
  // 创建就诊记录
  createVisit(data) {
    return apiClient.post('/visits', data)
  },
  
  // 根据就诊号获取就诊信息
  getVisitByVisitNo(visitNo) {
    return apiClient.get('/visits', { params: { visitNo } })
  },
  
  // 获取患者的就诊记录
  getVisitsByPatientId(patientId) {
    return apiClient.get(`/visits/patient/${patientId}`)
  },
  
  // 获取医生的就诊记录
  getVisitsByDoctorId(doctorId) {
    return apiClient.get(`/visits/doctor/${doctorId}`)
  },
  
  // 更新就诊状态
  updateVisitStatus(data) {
    return apiClient.post('/visits/status', data)
  },
  
  // 完成就诊
  completeVisit(data) {
    return apiClient.post('/visits/complete', data)
  },
  
  // 取消就诊
  cancelVisit(data) {
    return apiClient.post('/visits/cancel', data)
  },
  
  // 列表查询就诊记录
  listVisits(params) {
    return apiClient.get('/visits/list', { params })
  },
  
  // 获取就诊统计
  getVisitStats() {
    return apiClient.get('/visits/stats')
  }
}
