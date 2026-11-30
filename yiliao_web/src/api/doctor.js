import apiClient from './base'

export const doctorAPI = {
  // 获取医生列表
  getDoctors(params) {
    return apiClient.get('/doctors', { params })
  },
  
  // 根据ID获取医生信息
  getDoctorById(id) {
    return apiClient.get(`/doctors/${id}`)
  },
  
  // 根据科室获取医生列表
  getDoctorsByDepartment(departmentId) {
    return apiClient.get('/doctors/department', { params: { department: departmentId } })
  },
  
  // 获取医生统计
  getDoctorStats() {
    return apiClient.get('/doctors/stats')
  },

  // 新增医生
  createDoctor(data) {
    return apiClient.post('/doctors', data)
  },

  // 更新医生
  updateDoctor(id, data) {
    return apiClient.put(`/doctors/${id}`, data)
  },

  // 删除医生
  deleteDoctor(id) {
    return apiClient.delete(`/doctors/${id}`)
  }
}
