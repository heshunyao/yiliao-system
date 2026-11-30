<template>
  <div class="payment-management-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Wallet /></el-icon>
        <h1>支付管理</h1>
      </div>
    </div>
    
    <!-- 搜索表单 -->
    <el-card class="search-card">
      <div class="search-form">
        <el-row :gutter="16">
          <el-col :span="6">
            <el-input 
              v-model="searchForm.orderId" 
              placeholder="订单号"
              clearable
              size="small"
            ></el-input>
          </el-col>
          <el-col :span="6">
            <el-input 
              v-model="searchForm.patientId" 
              type="number" 
              placeholder="患者ID"
              clearable
              size="small"
            ></el-input>
          </el-col>
          <el-col :span="6">
            <el-select 
              v-model="searchForm.status" 
              placeholder="支付状态"
              clearable
              size="small"
            >
              <el-option label="全部" :value="0"></el-option>
              <el-option label="待支付" :value="1"></el-option>
              <el-option label="已支付" :value="2"></el-option>
              <el-option label="已取消" :value="3"></el-option>
              <el-option label="已退款" :value="4"></el-option>
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-button type="primary" size="small" @click="searchPayments">查询</el-button>
            <el-button size="small" @click="resetSearch">重置</el-button>
          </el-col>
        </el-row>
      </div>
    </el-card>
    
    <!-- 数据表格 -->
    <el-card class="data-card">
      <el-table 
        :data="paymentList" 
        style="width: 100%"
        stripe
        border
        highlight-current-row
        empty-text="暂无数据"
      >
        <el-table-column prop="orderId" label="订单号" width="180" align="center"></el-table-column>
        <el-table-column prop="patientId" label="患者ID" width="100" align="center"></el-table-column>
        <el-table-column prop="doctorId" label="医生ID" width="100" align="center"></el-table-column>
        <el-table-column prop="visitId" label="就诊ID" width="100" align="center"></el-table-column>
        <el-table-column prop="paymentType" label="支付类型" width="120" align="center">
          <template #default="scope">
            <el-tag size="small">{{ scope.row.paymentType === 'visit' ? '挂号费' : '药费' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="100" align="center">
          <template #default="scope">
            ¥{{ scope.row.amount.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="scope">
            <el-tag :type="getStatusType(scope.row.status)" size="small">
              {{ getStatusName(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="paymentMethod" label="支付方式" width="120" align="center"></el-table-column>
        <el-table-column prop="transactionId" label="交易ID" width="180" align="center"></el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180" align="center"></el-table-column>
        <el-table-column label="操作" width="220" align="center">
          <template #default="scope">
            <el-button type="primary" size="small" @click="viewPayment(scope.row)">查看</el-button>
            <el-button v-if="scope.row.status === 1" type="success" size="small" @click="mockPay(scope.row)">模拟支付</el-button>
            <el-button v-if="scope.row.status === 1" type="danger" size="small" @click="cancelPayment(scope.row)">取消</el-button>
            <el-button v-if="scope.row.status === 2" type="warning" size="small" @click="refundPayment(scope.row)">退款</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          layout="prev, pager, next, jumper, ->, total"
          :page-sizes="[10, 20, 50, 100]"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        ></el-pagination>
      </div>
    </el-card>
    
    <!-- 支付详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="支付详情" width="800px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="订单号">{{ currentPayment.orderId }}</el-descriptions-item>
        <el-descriptions-item label="患者ID">{{ currentPayment.patientId }}</el-descriptions-item>
        <el-descriptions-item label="医生ID">{{ currentPayment.doctorId }}</el-descriptions-item>
        <el-descriptions-item label="就诊ID">{{ currentPayment.visitId }}</el-descriptions-item>
        <el-descriptions-item label="支付类型">
          <el-tag>{{ currentPayment.paymentType === 'visit' ? '挂号费' : '药费' }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="金额">¥{{ currentPayment.amount.toFixed(2) }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(currentPayment.status)">{{ getStatusName(currentPayment.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="支付方式">{{ currentPayment.paymentMethod }}</el-descriptions-item>
        <el-descriptions-item label="交易ID">{{ currentPayment.transactionId || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注">{{ currentPayment.remark || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ currentPayment.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ currentPayment.updatedAt }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
    
    <!-- 退款对话框 -->
    <el-dialog v-model="showRefundDialog" title="退款" width="500px">
      <el-form :model="refundForm" :rules="refundRules" ref="refundFormRef">
        <el-form-item label="退款金额" prop="refundAmount">
          <el-input v-model="refundForm.refundAmount" type="number" :max="currentPayment.amount"></el-input>
        </el-form-item>
        <el-form-item label="退款原因" prop="refundReason">
          <el-input v-model="refundForm.refundReason" type="textarea"></el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="showRefundDialog = false">取消</el-button>
          <el-button type="primary" @click="handleRefund">确认退款</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Wallet } from '@element-plus/icons-vue'
import { paymentAPI } from '../api/payment'
import { ElMessage } from 'element-plus'

const paymentList = ref([])
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

const searchForm = reactive({
  orderId: '',
  patientId: '',
  status: 0
})

const showDetailDialog = ref(false)
const showRefundDialog = ref(false)
const currentPayment = ref({})

const refundFormRef = ref(null)
const refundForm = reactive({
  refundAmount: '',
  refundReason: ''
})

const refundRules = {
  refundAmount: [{ required: true, message: '请输入退款金额', trigger: 'blur' }],
  refundReason: [{ required: true, message: '请输入退款原因', trigger: 'blur' }]
}

const getStatusType = (status) => {
  switch (status) {
    case 1:
      return 'info'
    case 2:
      return 'success'
    case 3:
      return 'danger'
    case 4:
      return 'warning'
    default:
      return ''
  }
}

const getStatusName = (status) => {
  switch (status) {
    case 1:
      return '待支付'
    case 2:
      return '已支付'
    case 3:
      return '已取消'
    case 4:
      return '已退款'
    default:
      return '未知'
  }
}

const loadPayments = async () => {
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize
    }
    if (searchForm.orderId) params.orderId = searchForm.orderId
    if (searchForm.patientId) params.patientId = searchForm.patientId
    if (searchForm.status !== 0) params.status = searchForm.status
    
    const response = await paymentAPI.listPayments(params)
    if (response) {
      paymentList.value = response.data.list || response.data.payments || response.data.items || []
      pagination.total = response.data.total || 0
    }
  } catch (error) {
    ElMessage.error('加载支付记录失败')
    console.error(error)
  }
}

const searchPayments = () => {
  pagination.page = 1
  loadPayments()
}

const resetSearch = () => {
  searchForm.orderId = ''
  searchForm.patientId = ''
  searchForm.status = 0
  searchPayments()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadPayments()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  loadPayments()
}

const viewPayment = async (payment) => {
  try {
    const response = await paymentAPI.getPaymentByOrderId(payment.orderId)
    if (response) {
      currentPayment.value = response.data
      showDetailDialog.value = true
    }
  } catch (error) {
    ElMessage.error('获取支付详情失败')
    console.error(error)
  }
}

const mockPay = async (payment) => {
  try {
    const response = await paymentAPI.mockPay(payment.orderId)
    if (response) {
      ElMessage.success('模拟支付成功')
      loadPayments()
    }
  } catch (error) {
    ElMessage.error('模拟支付失败')
    console.error(error)
  }
}

const cancelPayment = async (payment) => {
  try {
    const response = await paymentAPI.cancelPayment(payment.orderId)
    if (response) {
      ElMessage.success('取消支付成功')
      loadPayments()
    }
  } catch (error) {
    ElMessage.error('取消支付失败')
    console.error(error)
  }
}

const refundPayment = (payment) => {
  currentPayment.value = payment
  refundForm.refundAmount = payment.amount
  refundForm.refundReason = ''
  showRefundDialog.value = true
}

const handleRefund = async () => {
  if (!refundFormRef.value) return
  
  await refundFormRef.value.validate(async (valid) => {
    if (valid) {
      try {
        const response = await paymentAPI.refundPayment({
          orderId: currentPayment.value.orderId,
          refundAmount: refundForm.refundAmount,
          refundReason: refundForm.refundReason
        })
        if (response) {
          ElMessage.success('退款成功')
          showRefundDialog.value = false
          loadPayments()
        }
      } catch (error) {
        ElMessage.error('退款失败')
        console.error(error)
      }
    }
  })
}

onMounted(() => {
  loadPayments()
})
</script>

<style scoped>
.payment-management-container {
  padding: 0;
}

/* 页面头部样式 */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-icon {
  font-size: 24px;
  color: #1890ff;
}

.page-header h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

/* 搜索卡片样式 */
.search-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.09);
  border: 1px solid #e8e8e8;
  margin-bottom: 24px;
}

.search-form {
  padding: 16px 0;
}

/* 数据卡片样式 */
.data-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.09);
  border: 1px solid #e8e8e8;
}

/* 分页样式 */
.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

/* 对话框样式 */
.el-dialog__header {
  background-color: #f0f2f5;
  border-bottom: 1px solid #e8e8e8;
}

.el-dialog__title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.el-form-item__label {
  font-weight: 500;
  color: #606266;
}

.el-descriptions {
  font-size: 14px;
}

.el-descriptions__label {
  font-weight: 500;
  color: #606266;
}

.el-descriptions__content {
  color: #303133;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
