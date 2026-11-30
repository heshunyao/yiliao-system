<template>
  <div class="visit-management-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Calendar /></el-icon>
        <h1>就诊管理</h1>
      </div>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建就诊记录
      </el-button>
    </div>
    
    <!-- 搜索表单 -->
    <el-card class="search-card">
      <div class="search-form">
        <el-row :gutter="16">
          <el-col :span="6">
            <el-input 
              v-model="searchForm.visitNo" 
              placeholder="就诊号"
              clearable
              size="small"
            ></el-input>
          </el-col>
          <el-col :span="6">
            <el-input 
              v-model="searchForm.patientName" 
              placeholder="患者姓名"
              clearable
              size="small"
            ></el-input>
          </el-col>
          <el-col :span="6">
            <el-select 
              v-model="searchForm.status" 
              placeholder="状态"
              clearable
              size="small"
            >
              <el-option label="全部" :value="0"></el-option>
              <el-option label="已挂号" :value="1"></el-option>
              <el-option label="就诊中" :value="2"></el-option>
              <el-option label="已完成" :value="3"></el-option>
              <el-option label="已取消" :value="4"></el-option>
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-button type="primary" size="small" @click="searchVisits">查询</el-button>
            <el-button size="small" @click="resetSearch">重置</el-button>
          </el-col>
        </el-row>
      </div>
    </el-card>
    
    <!-- 数据表格 -->
    <el-card class="data-card">
      <el-table 
        :data="visitList" 
        style="width: 100%" 
        @row-click="handleRowClick"
        stripe
        border
        highlight-current-row
        empty-text="暂无数据"
      >
        <el-table-column prop="visitNo" label="就诊号" width="180" align="center"></el-table-column>
        <el-table-column prop="patientName" label="患者姓名" width="120" align="center"></el-table-column>
        <el-table-column prop="doctorName" label="医生" width="120" align="center"></el-table-column>
        <el-table-column prop="departmentName" label="科室" width="150" align="center"></el-table-column>
        <el-table-column prop="visitDate" label="就诊日期" width="180" align="center"></el-table-column>
        <el-table-column prop="visitTime" label="就诊时间" width="120" align="center"></el-table-column>
        <el-table-column prop="statusName" label="状态" width="100" align="center">
          <template #default="scope">
            <el-tag :type="getStatusType(scope.row.status)" size="small">
              {{ scope.row.statusName }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="orderId" label="订单号" width="150" align="center"></el-table-column>
        <el-table-column prop="paymentId" label="支付ID" width="150" align="center"></el-table-column>
        <el-table-column label="操作" width="220" align="center">
          <template #default="scope">
            <el-button type="primary" size="small" @click="viewVisit(scope.row)">查看</el-button>
            <el-button v-if="scope.row.status === 1" type="success" size="small" @click="startVisit(scope.row)">开始就诊</el-button>
            <el-button v-if="scope.row.status === 2" type="success" size="small" @click="completeVisit(scope.row)">完成就诊</el-button>
            <el-button v-if="scope.row.status === 1" type="danger" size="small" @click="cancelVisit(scope.row)">取消</el-button>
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
    
    <!-- 创建就诊记录对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建就诊记录" width="600px">
      <el-form :model="createForm" :rules="createRules" ref="createFormRef">
        <el-form-item label="患者ID" prop="patientId">
          <el-input v-model="createForm.patientId" type="number"></el-input>
        </el-form-item>
        <el-form-item label="患者姓名" prop="patientName">
          <el-input v-model="createForm.patientName"></el-input>
        </el-form-item>
        <el-form-item label="医生ID" prop="doctorId">
          <el-input v-model="createForm.doctorId" type="number"></el-input>
        </el-form-item>
        <el-form-item label="科室ID" prop="departmentId">
          <el-input v-model="createForm.departmentId" type="number"></el-input>
        </el-form-item>
        <el-form-item label="就诊日期" prop="visitDate">
          <el-date-picker
            v-model="createForm.visitDate"
            type="date"
            placeholder="选择日期"
            style="width: 100%"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="就诊时间" prop="visitTime">
          <el-select v-model="createForm.visitTime">
            <el-option label="08:00-09:00" value="08:00-09:00"></el-option>
            <el-option label="09:00-10:00" value="09:00-10:00"></el-option>
            <el-option label="10:00-11:00" value="10:00-11:00"></el-option>
            <el-option label="14:00-15:00" value="14:00-15:00"></el-option>
            <el-option label="15:00-16:00" value="15:00-16:00"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="createForm.description" type="textarea"></el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="showCreateDialog = false">取消</el-button>
          <el-button type="primary" @click="handleCreate">创建</el-button>
        </span>
      </template>
    </el-dialog>
    
    <!-- 就诊详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="就诊详情" width="800px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="就诊号">{{ currentVisit.visitNo }}</el-descriptions-item>
        <el-descriptions-item label="患者姓名">{{ currentVisit.patientName }}</el-descriptions-item>
        <el-descriptions-item label="医生姓名">{{ currentVisit.doctorName }}</el-descriptions-item>
        <el-descriptions-item label="科室">{{ currentVisit.departmentName }}</el-descriptions-item>
        <el-descriptions-item label="就诊日期">{{ currentVisit.visitDate }}</el-descriptions-item>
        <el-descriptions-item label="就诊时间">{{ currentVisit.visitTime }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(currentVisit.status)">{{ currentVisit.statusName }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="订单号">{{ currentVisit.orderId || '-' }}</el-descriptions-item>
        <el-descriptions-item label="支付ID">{{ currentVisit.paymentId || '-' }}</el-descriptions-item>
        <el-descriptions-item label="诊断">{{ currentVisit.diagnosis || '-' }}</el-descriptions-item>
        <el-descriptions-item label="治疗方案" :span="2">{{ currentVisit.treatment || '-' }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ currentVisit.remark || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
    
    <!-- 完成就诊对话框 -->
    <el-dialog
      v-model="showCompleteDialog"
      width="680px"
      class="medical-dialog"
      :close-on-click-modal="false"
      destroy-on-close
    >
      <template #header>
        <div class="complete-head">
          <span class="complete-head__bar"></span>
          <div>
            <h3>完成就诊</h3>
            <p>填写本次诊疗结论，提交后该次就诊将结束并归档</p>
          </div>
        </div>
      </template>

      <div class="patient-summary">
        <div class="summary-item">
          <span>患者</span>
          <strong>{{ currentVisit.patientName || '-' }}</strong>
        </div>
        <div class="summary-item">
          <span>就诊号</span>
          <strong>{{ currentVisit.visitNo || '-' }}</strong>
        </div>
        <div class="summary-item">
          <span>接诊医生</span>
          <strong>{{ currentVisit.doctorName || '-' }}</strong>
        </div>
        <div class="summary-item">
          <span>科室</span>
          <strong>{{ currentVisit.departmentName || '-' }}</strong>
        </div>
      </div>

      <el-form
        :model="completeForm"
        :rules="completeRules"
        ref="completeFormRef"
        label-position="top"
      >
        <el-form-item label="诊断结论" prop="diagnosis">
          <el-input
            v-model="completeForm.diagnosis"
            type="textarea"
            :rows="4"
            maxlength="200"
            show-word-limit
            placeholder="请输入诊断结论，例如：急性上呼吸道感染"
          ></el-input>
        </el-form-item>
        <el-form-item label="治疗方案" prop="treatment">
          <el-input
            v-model="completeForm.treatment"
            type="textarea"
            :rows="4"
            maxlength="300"
            show-word-limit
            placeholder="请输入治疗方案，例如：口服药物 3 天，多饮水，一周后复诊"
          ></el-input>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="completeForm.remark"
            type="textarea"
            :rows="3"
            maxlength="200"
            show-word-limit
            placeholder="医嘱、注意事项等补充说明（选填）"
          ></el-input>
        </el-form-item>
      </el-form>

      <template #footer>
        <span class="dialog-footer">
          <el-button @click="showCompleteDialog = false">取消</el-button>
          <el-button type="primary" :loading="completeLoading" @click="handleComplete">
            <el-icon><Check /></el-icon>
            提交并完成
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Plus, Calendar, Check } from '@element-plus/icons-vue'
import { visitAPI } from '../api/visit'
import { ElMessage } from 'element-plus'

const visitList = ref([])
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

const searchForm = reactive({
  visitNo: '',
  patientName: '',
  status: 0
})

const showCreateDialog = ref(false)
const showDetailDialog = ref(false)
const showCompleteDialog = ref(false)
const currentVisit = ref({})

const createFormRef = ref(null)
const createForm = reactive({
  patientId: '',
  patientName: '',
  doctorId: '',
  departmentId: '',
  visitDate: new Date(),
  visitTime: '',
  description: ''
})

const createRules = {
  patientId: [{ required: true, message: '请输入患者ID', trigger: 'blur' }],
  patientName: [{ required: true, message: '请输入患者姓名', trigger: 'blur' }],
  doctorId: [{ required: true, message: '请输入医生ID', trigger: 'blur' }],
  departmentId: [{ required: true, message: '请输入科室ID', trigger: 'blur' }],
  visitDate: [{ required: true, message: '请选择就诊日期', trigger: 'change' }],
  visitTime: [{ required: true, message: '请选择就诊时间', trigger: 'change' }]
}

const completeFormRef = ref(null)
const completeLoading = ref(false)
const completeForm = reactive({
  diagnosis: '',
  treatment: '',
  remark: ''
})

const completeRules = {
  diagnosis: [{ required: true, message: '请输入诊断', trigger: 'blur' }],
  treatment: [{ required: true, message: '请输入治疗方案', trigger: 'blur' }]
}

const getStatusType = (status) => {
  switch (status) {
    case 1:
      return 'info'
    case 2:
      return 'warning'
    case 3:
      return 'success'
    case 4:
      return 'danger'
    default:
      return ''
  }
}

const loadVisits = async () => {
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize
    }
    if (searchForm.visitNo) params.visitNo = searchForm.visitNo
    if (searchForm.patientName) params.patientName = searchForm.patientName
    if (searchForm.status !== 0) params.status = searchForm.status
    
    const response = await visitAPI.listVisits(params)
    if (response) {
      visitList.value = response.data.list || response.data.items || []
      pagination.total = response.data.total || 0
    }
  } catch (error) {
    ElMessage.error('加载就诊记录失败')
    console.error(error)
  }
}

const searchVisits = () => {
  pagination.page = 1
  loadVisits()
}

const resetSearch = () => {
  searchForm.visitNo = ''
  searchForm.patientName = ''
  searchForm.status = 0
  searchVisits()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadVisits()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  loadVisits()
}

const handleRowClick = (row) => {
  viewVisit(row)
}

const viewVisit = async (visit) => {
  try {
    const response = await visitAPI.getVisitByVisitNo(visit.visitNo)
    if (response) {
      currentVisit.value = response.data
      showDetailDialog.value = true
    }
  } catch (error) {
    ElMessage.error('获取就诊详情失败')
    console.error(error)
  }
}

const startVisit = async (visit) => {
  try {
    const response = await visitAPI.updateVisitStatus({
      visitNo: visit.visitNo,
      status: 2
    })
    if (response) {
      ElMessage.success('开始就诊成功')
      loadVisits()
    }
  } catch (error) {
    ElMessage.error('开始就诊失败')
    console.error(error)
  }
}

const completeVisit = (visit) => {
  currentVisit.value = visit
  completeForm.diagnosis = ''
  completeForm.treatment = ''
  completeForm.remark = ''
  showCompleteDialog.value = true
}

const handleComplete = async () => {
  if (!completeFormRef.value) return
  
  await completeFormRef.value.validate(async (valid) => {
    if (valid) {
      completeLoading.value = true
      try {
        const response = await visitAPI.completeVisit({
          visitNo: currentVisit.value.visitNo,
          diagnosis: completeForm.diagnosis,
          treatment: completeForm.treatment,
          remark: completeForm.remark
        })
        if (response) {
          ElMessage.success('完成就诊成功')
          showCompleteDialog.value = false
          loadVisits()
        }
      } catch (error) {
        ElMessage.error('完成就诊失败')
        console.error(error)
      } finally {
        completeLoading.value = false
      }
    }
  })
}

const cancelVisit = async (visit) => {
  try {
    const response = await visitAPI.cancelVisit({
      visitNo: visit.visitNo,
      remark: '用户取消'
    })
    if (response) {
      ElMessage.success('取消就诊成功')
      loadVisits()
    }
  } catch (error) {
    ElMessage.error('取消就诊失败')
    console.error(error)
  }
}

const handleCreate = async () => {
  if (!createFormRef.value) return
  
  await createFormRef.value.validate(async (valid) => {
    if (valid) {
      try {
        const data = {
          patientId: createForm.patientId,
          patientName: createForm.patientName,
          doctorId: createForm.doctorId,
          departmentId: createForm.departmentId,
          visitDate: createForm.visitDate.toISOString(),
          visitTime: createForm.visitTime,
          description: createForm.description
        }
        
        const response = await visitAPI.createVisit(data)
        if (response) {
          ElMessage.success('创建就诊记录成功')
          showCreateDialog.value = false
          loadVisits()
          
          // 重置表单
          createForm.patientId = ''
          createForm.patientName = ''
          createForm.doctorId = ''
          createForm.departmentId = ''
          createForm.visitDate = new Date()
          createForm.visitTime = ''
          createForm.description = ''
        }
      } catch (error) {
        ElMessage.error('创建就诊记录失败')
        console.error(error)
      }
    }
  })
}

onMounted(() => {
  loadVisits()
})
</script>

<style scoped>
.visit-management-container {
  padding: 0;
}

/* 页面头部样式 */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-icon {
  font-size: 22px;
  color: var(--medical-primary);
}

.page-header h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--medical-text);
}

/* 搜索卡片样式 */
.search-card {
  margin-bottom: 16px;
}

.search-form {
  padding: 0;
}

/* 数据卡片样式 */
.data-card {
  margin-bottom: 0;
}

/* 分页样式 */
.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

/* 完成就诊弹窗 */
.complete-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.complete-head__bar {
  width: 4px;
  height: 36px;
  border-radius: 4px;
  background: linear-gradient(180deg, #1677ff, #41b3ff);
  flex-shrink: 0;
}

.complete-head h3 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
  color: var(--medical-text);
  line-height: 1.4;
}

.complete-head p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--medical-text-muted);
}

.patient-summary {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px 24px;
  padding: 14px 16px;
  margin-bottom: 20px;
  background: #f7faff;
  border: 1px solid #e8f1ff;
  border-radius: 10px;
}

.summary-item {
  display: flex;
  align-items: baseline;
  gap: 10px;
  min-width: 0;
}

.summary-item span {
  font-size: 12px;
  color: var(--medical-text-muted);
  flex-shrink: 0;
}

.summary-item strong {
  font-size: 14px;
  font-weight: 600;
  color: var(--medical-text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.medical-dialog :deep(.el-textarea__inner) {
  border-radius: 8px;
}
</style>

<style scoped>
.visit-management-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h1 {
  font-size: 24px;
  font-weight: bold;
  margin: 0;
}

.search-form {
  margin-bottom: 20px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
