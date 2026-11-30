import apiClient from './base'

export const drugAPI = {
  // 药品
  list(params) {
    return apiClient.get('/drugs', { params })
  },
  search(keyword, params) {
    return apiClient.get('/drugs/search', { params: { keyword, ...params } })
  },
  getById(id) {
    return apiClient.get(`/drugs/${id}`)
  },
  create(data) {
    return apiClient.post('/drugs', data)
  },
  update(id, data) {
    return apiClient.put(`/drugs/${id}`, data)
  },
  remove(id) {
    return apiClient.delete(`/drugs/${id}`)
  },

  // 库存
  listStocks(params) {
    return apiClient.get('/stocks', { params })
  },
  listLowStocks() {
    return apiClient.get('/stocks/low')
  },
  updateStock(data) {
    return apiClient.post('/stocks', data)
  }
}
