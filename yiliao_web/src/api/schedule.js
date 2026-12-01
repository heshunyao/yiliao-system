import apiClient from './base'

export const scheduleAPI = {
  // 分页查询排班（不指定条件时返回全部）
  listAll(params = {}) {
    return apiClient.get('/schedules', { params })
  },
  // 按医生查询排班
  listByDoctor(doctorId) {
    return apiClient.get('/schedules/doctor', { params: { doctorId } })
  },
  // 按日期查询排班
  listByDate(date) {
    return apiClient.get('/schedules/date', { params: { date } })
  },
  // 按医生和日期查询排班
  listByDoctorAndDate(doctorId, date) {
    return apiClient.get('/schedules/doctor-date', { params: { doctorId, date } })
  },
  getById(id) {
    return apiClient.get(`/schedules/${id}`)
  },
  create(data) {
    return apiClient.post('/schedules', data)
  },
  update(id, data) {
    return apiClient.put(`/schedules/${id}`, data)
  },
  remove(id) {
    return apiClient.delete(`/schedules/${id}`)
  }
}
