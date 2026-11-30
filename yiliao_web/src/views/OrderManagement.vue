<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Tickets /></el-icon>
        <h1>订单管理</h1>
      </div>
      <el-button type="primary" @click="openCreate"><el-icon><Plus /></el-icon>新建订单</el-button>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true">
        <el-form-item label="订单号">
          <el-input v-model="filter.orderNo" placeholder="订单号" clearable style="width: 200px" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="filter.orderType" placeholder="全部" clearable style="width: 140px">
            <el-option label="挂号单" :value="1" />
            <el-option label="药品单" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filter.status" placeholder="全部" clearable style="width: 140px">
            <el-option label="未支付" :value="1" />
            <el-option label="已支付" :value="2" />
            <el-option label="已取消" :value="3" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search">查询</el-button>
          <el-button @click="reset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="data-card">
      <el-table v-loading="loading" :data="orders" stripe border empty-text="暂无订单">
        <el-table-column prop="orderNo" label="订单号" min-width="190" show-overflow-tooltip />
        <el-table-column prop="patientName" label="患者" width="120" align="center" />
        <el-table-column prop="patientId" label="患者ID" width="90" align="center" />
        <el-table-column label="类型" width="100" align="center">
          <template #default="{ row }">{{ row.orderTypeName || (row.orderType === 1 ? '挂号单' : '药品单') }}</template>
        </el-table-column>
        <el-table-column label="金额" width="110" align="center">
          <template #default="{ row }">{{ formatMoney(row.amount) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ row.statusName || statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="160" show-overflow-tooltip />
        <el-table-column label="创建时间" width="180" align="center">
          <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="180" align="center">
          <template #default="{ row }">
            <el-button v-if="row.status === 1" type="success" link @click="markPaid(row)">确认支付</el-button>
            <el-button v-if="row.status === 1" type="danger" link @click="cancel(row)">取消</el-button>
            <span v-if="row.status !== 1" class="text-muted">-</span>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          layout="prev, pager, next, jumper, ->, total"
          :page-sizes="[10, 20, 50]"
          @size-change="handleSizeChange"
          @current-change="loadOrders"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" title="新建订单" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="患者ID" prop="patientId">
          <el-input-number v-model="form.patientId" :min="1" />
        </el-form-item>
        <el-form-item label="患者姓名" prop="patientName">
          <el-input v-model="form.patientName" />
        </el-form-item>
        <el-form-item label="订单类型" prop="orderType">
          <el-select v-model="form.orderType" style="width: 100%">
            <el-option label="挂号单" :value="1" />
            <el-option label="药品单" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="金额" prop="amount">
          <el-input-number v-model="form.amount" :min="0.01" :precision="2" :step="1" />
        </el-form-item>
        <el-form-item label="关联单号" prop="relatedId">
          <el-input v-model="form.relatedId" placeholder="就诊ID / 处方ID" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Tickets } from '@element-plus/icons-vue'
import { orderAPI } from '../api/order'

const loading = ref(false)
const submitting = ref(false)
const orders = ref([])
const pagination = reactive({ page: 1, pageSize: 10, total: 0 })
const filter = reactive({ orderNo: '', orderType: null, status: null })

const dialogVisible = ref(false)
const formRef = ref(null)
const form = reactive({
  patientId: null,
  patientName: '',
  orderType: 1,
  amount: 0,
  relatedId: '',
  description: ''
})

const rules = {
  patientId: [{ required: true, message: '请输入患者ID', trigger: 'blur' }],
  patientName: [{ required: true, message: '请输入患者姓名', trigger: 'blur' }],
  orderType: [{ required: true, message: '请选择订单类型', trigger: 'change' }],
  amount: [{ required: true, message: '请输入金额', trigger: 'blur' }],
  relatedId: [{ required: true, message: '请输入关联单号', trigger: 'blur' }]
}

const formatMoney = (value) => `￥${Number(value || 0).toFixed(2)}`
const formatDate = (value) => (value ? String(value).replace('T', ' ').slice(0, 19) : '-')
const statusLabel = (status) => ({ 1: '未支付', 2: '已支付', 3: '已取消' }[status] || '未知')
const statusType = (status) => ({ 1: 'warning', 2: 'success', 3: 'info' }[status] || 'info')

const loadOrders = async () => {
  loading.value = true
  try {
    const params = { page: pagination.page, pageSize: pagination.pageSize }
    if (filter.orderNo) params.orderNo = filter.orderNo
    if (filter.orderType) params.orderType = filter.orderType
    if (filter.status) params.status = filter.status

    const res = await orderAPI.list(params)
    const data = res.data || {}
    orders.value = data.list || []
    pagination.total = data.total || 0
  } catch (e) {
    ElMessage.error(e.message || '加载订单失败')
  } finally {
    loading.value = false
  }
}

const search = () => {
  pagination.page = 1
  loadOrders()
}

const reset = () => {
  filter.orderNo = ''
  filter.orderType = null
  filter.status = null
  search()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadOrders()
}

const openCreate = () => {
  Object.assign(form, { patientId: null, patientName: '', orderType: 1, amount: 0, relatedId: '', description: '' })
  dialogVisible.value = true
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    await orderAPI.create({ ...form })
    ElMessage.success('订单创建成功')
    dialogVisible.value = false
    loadOrders()
  } catch (e) {
    ElMessage.error(e.message || '创建订单失败')
  } finally {
    submitting.value = false
  }
}

const markPaid = async (row) => {
  try {
    await ElMessageBox.confirm(`确认将订单 ${row.orderNo} 标记为已支付？`, '提示', { type: 'warning' })
    await orderAPI.updateStatus({ orderNo: row.orderNo, status: 2 })
    ElMessage.success('状态已更新')
    loadOrders()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '更新失败')
  }
}

const cancel = async (row) => {
  try {
    await ElMessageBox.confirm(`确认取消订单 ${row.orderNo}？`, '提示', { type: 'warning' })
    await orderAPI.cancel(row.orderNo)
    ElMessage.success('订单已取消')
    loadOrders()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '取消失败')
  }
}

onMounted(loadOrders)
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-icon {
  font-size: 22px;
  color: #1890ff;
}

.page-header h1 {
  margin: 0;
  font-size: 22px;
  color: #303133;
}

.filter-card {
  margin-bottom: 20px;
  border-radius: 8px;
}

.data-card {
  border-radius: 8px;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

.text-muted {
  color: #c0c4cc;
}
</style>
