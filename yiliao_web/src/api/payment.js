import apiClient from './base'

export const paymentAPI = {
  // 创建支付订单
  createPayment(data) {
    return apiClient.post('/payments', data)
  },
  
  // 根据订单号获取支付信息
  getPaymentByOrderId(orderId) {
    return apiClient.get('/payments', { params: { orderId } })
  },
  
  // 获取患者的支付列表
  getPaymentsByPatientId(patientId, page, pageSize) {
    return apiClient.get(`/payments/patient/${patientId}`, {
      params: { page, pageSize }
    })
  },
  
  // 获取支付列表
  listPayments(params) {
    return apiClient.get('/payments/list', {
      params: { page: params.page, pageSize: params.pageSize }
    })
  },
  
  // 模拟支付
  mockPay(orderId) {
    return apiClient.get('/payments/mock/pay', { params: { orderId } })
  },
  
  // 取消支付
  cancelPayment(orderId) {
    return apiClient.post('/payments/cancel', null, { params: { orderId } })
  },
  
  // 退款
  refundPayment(data) {
    return apiClient.post('/payments/refund', null, { params: data })
  },
  
  // 获取支付统计
  getPaymentStats() {
    return apiClient.get('/payments/stats')
  }
}
