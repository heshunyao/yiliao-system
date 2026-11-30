<template>
  <div class="prescription-management-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Document /></el-icon>
        <h1>处方管理</h1>
      </div>
      <el-button type="primary" @click="goCreate">
        <el-icon><Plus /></el-icon>
        开处方
      </el-button>
      <el-button @click="loadPrescriptions">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <!-- 数据表格 -->
    <el-card class="data-card">
      <el-table
        v-loading="loading"
        :data="prescriptionList"
        style="width: 100%"
        stripe
        border
        empty-text="暂无数据"
      >
        <el-table-column prop="id" label="处方ID" width="90" align="center"></el-table-column>
        <el-table-column prop="patientId" label="患者ID" width="100" align="center"></el-table-column>
        <el-table-column label="医生" width="140" align="center">
          <template #default="scope">
            {{ scope.row.doctor && scope.row.doctor.name ? scope.row.doctor.name : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="diagnosis" label="诊断" min-width="200" show-overflow-tooltip></el-table-column>
        <el-table-column label="总金额" width="120" align="center">
          <template #default="scope">{{ formatMoney(scope.row.totalAmount) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="scope">
            <el-tag :type="scope.row.status === 1 ? 'success' : 'info'" size="small">
              {{ scope.row.status === 1 ? '有效' : '无效' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="200" align="center">
          <template #default="scope">{{ formatDate(scope.row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" align="center">
          <template #default="scope">
            <el-button type="primary" size="small" @click="viewDetail(scope.row)">查看详情</el-button>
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

    <!-- 处方详情对话框：展示多表关联结果（处方 -> 明细 -> 药品） -->
    <el-dialog v-model="detailVisible" title="处方详情（关联处方明细与药品）" width="860px">
      <el-descriptions v-if="detail" :column="2" border>
        <el-descriptions-item label="处方ID">{{ detail.id }}</el-descriptions-item>
        <el-descriptions-item label="患者ID">{{ detail.patientId }}</el-descriptions-item>
        <el-descriptions-item label="医生">
          {{ detail.doctor && detail.doctor.name ? detail.doctor.name : '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="就诊ID">{{ detail.visitId || '-' }}</el-descriptions-item>
        <el-descriptions-item label="诊断" :span="2">{{ detail.diagnosis || '-' }}</el-descriptions-item>
        <el-descriptions-item label="总金额">{{ formatMoney(detail.totalAmount) }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(detail.createdAt) }}</el-descriptions-item>
      </el-descriptions>

      <el-table
        :data="detail && detail.items ? detail.items : []"
        style="width: 100%; margin-top: 16px"
        border
        stripe
        size="small"
        empty-text="暂无药品明细"
      >
        <el-table-column prop="drug.name" label="药品名称" min-width="140"></el-table-column>
        <el-table-column prop="drug.code" label="药品编码" width="120" align="center"></el-table-column>
        <el-table-column prop="drug.spec" label="规格" width="120" align="center"></el-table-column>
        <el-table-column prop="drug.unit" label="单位" width="80" align="center"></el-table-column>
        <el-table-column label="单价" width="100" align="center">
          <template #default="scope">{{ formatMoney(scope.row.drug && scope.row.drug.price) }}</template>
        </el-table-column>
        <el-table-column prop="quantity" label="数量" width="80" align="center"></el-table-column>
        <el-table-column label="小计" width="110" align="center">
          <template #default="scope">{{ formatMoney(scope.row.totalPrice) }}</template>
        </el-table-column>
        <el-table-column prop="usage" label="用法用量" min-width="140"></el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Document, Plus, Refresh } from '@element-plus/icons-vue'
import { prescriptionAPI } from '../api/prescription'

const router = useRouter()
const loading = ref(false)
const prescriptionList = ref([])
const pagination = ref({ page: 1, pageSize: 10, total: 0 })
const detailVisible = ref(false)
const detail = ref(null)

// 加载处方列表
const loadPrescriptions = async () => {
  loading.value = true
  try {
    const res = await prescriptionAPI.listPrescriptions({
      page: pagination.value.page,
      pageSize: pagination.value.pageSize
    })
    const data = res.data || {}
    prescriptionList.value = data.list || data.prescriptions || []
    pagination.value.total = data.total || 0
  } catch (e) {
    ElMessage.error('获取处方列表失败')
  } finally {
    loading.value = false
  }
}

// 查看详情，调用 /prescriptions/:id/detail（处方 -> 明细 -> 药品）
const viewDetail = async (row) => {
  try {
    const res = await prescriptionAPI.getPrescriptionDetail(row.id)
    detail.value = res.data
    detailVisible.value = true
  } catch (e) {
    ElMessage.error('获取处方详情失败')
  }
}

const handleSizeChange = (size) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  loadPrescriptions()
}

const goCreate = () => {
  router.push('/prescriptions/create')
}

const handleCurrentChange = (page) => {
  pagination.value.page = page
  loadPrescriptions()
}

const formatMoney = (value) => `￥${Number(value || 0).toFixed(2)}`

// 后端时间为 ISO 格式，显示成 yyyy-MM-dd HH:mm:ss
const formatDate = (value) => {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

onMounted(loadPrescriptions)
</script>

<style scoped>
.prescription-management-container {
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
</style>
