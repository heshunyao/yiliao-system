import apiClient from './base'

export const orderAPI = {
  list(params) {
    return apiClient.get('/orders', { params })
  },
  getById(id) {
    return apiClient.get(`/orders/${id}`)
  },
  getByNo(orderNo) {
    return apiClient.get('/orders/detail', { params: { orderNo } })
  },
  create(data) {
    return apiClient.post('/orders', data)
  },
  updateStatus(data) {
    return apiClient.put('/orders/status', data)
  },
  cancel(orderNo) {
    return apiClient.post('/orders/cancel', null, { params: { orderNo } })
  }
}
