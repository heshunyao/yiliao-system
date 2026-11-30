import apiClient from './base'

export const departmentAPI = {
  list(params) {
    return apiClient.get('/departments', { params })
  },
  getById(id) {
    return apiClient.get(`/departments/${id}`)
  },
  getDoctors(id) {
    return apiClient.get(`/departments/${id}/doctors`)
  },
  create(data) {
    return apiClient.post('/departments', data)
  },
  update(id, data) {
    return apiClient.put(`/departments/${id}`, data)
  },
  remove(id) {
    return apiClient.delete(`/departments/${id}`)
  }
}
