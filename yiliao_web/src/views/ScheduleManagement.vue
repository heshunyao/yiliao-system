<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Clock /></el-icon>
        <h1>排班管理</h1>
      </div>
      <el-button type="primary" @click="openCreate"><el-icon><Plus /></el-icon>新增排班</el-button>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true">
        <el-form-item label="医生">
          <el-select v-model="filter.doctorId" placeholder="全部医生" clearable style="width: 200px" @change="loadSchedules">
            <el-option v-for="doc in doctors" :key="doc.id" :label="`${doc.name}（${doc.department}）`" :value="doc.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期">
          <el-date-picker v-model="filter.date" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" clearable @change="loadSchedules" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadSchedules">查询</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="data-card">
      <el-table v-loading="loading" :data="schedules" stripe border empty-text="暂无排班">
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column label="医生" width="150" align="center">
          <template #default="{ row }">{{ row.doctor?.name || row.doctorName || `医生#${row.doctorId}` }}</template>
        </el-table-column>
        <el-table-column prop="date" label="日期" width="140" align="center" />
        <el-table-column prop="startTime" label="开始时间" width="120" align="center" />
        <el-table-column prop="endTime" label="结束时间" width="120" align="center" />
        <el-table-column prop="available" label="可约数量" width="110" align="center" />
        <el-table-column label="状态" width="110" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '可预约' : '不可约' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="openEdit(row)">编辑</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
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
          @current-change="loadSchedules"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑排班' : '新增排班'" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <template v-if="!form.id">
          <el-form-item label="医生" prop="doctorId">
            <el-select v-model="form.doctorId" placeholder="请选择医生" style="width: 100%">
              <el-option v-for="doc in doctors" :key="doc.id" :label="`${doc.name}（${doc.department}）`" :value="doc.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="日期" prop="date">
            <el-date-picker v-model="form.date" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
          <el-form-item label="开始时间" prop="startTime">
            <el-time-picker v-model="form.startTime" value-format="HH:mm" format="HH:mm" style="width: 100%" />
          </el-form-item>
          <el-form-item label="结束时间" prop="endTime">
            <el-time-picker v-model="form.endTime" value-format="HH:mm" format="HH:mm" style="width: 100%" />
          </el-form-item>
        </template>
        <el-form-item label="可约数量">
          <el-input-number v-model="form.available" :min="0" :max="200" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">可预约</el-radio>
            <el-radio :value="0">不可约</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Clock, Plus } from '@element-plus/icons-vue'
import { scheduleAPI } from '../api/schedule'
import { doctorAPI } from '../api/doctor'

const loading = ref(false)
const submitting = ref(false)
const schedules = ref([])
const doctors = ref([])
const pagination = reactive({ page: 1, pageSize: 10, total: 0 })
const filter = reactive({ doctorId: null, date: '' })

const dialogVisible = ref(false)
const formRef = ref(null)
const form = reactive({
  id: 0,
  doctorId: null,
  date: '',
  startTime: '',
  endTime: '',
  available: 10,
  status: 1
})

const rules = {
  doctorId: [{ required: true, message: '请选择医生', trigger: 'change' }],
  date: [{ required: true, message: '请选择日期', trigger: 'change' }],
  startTime: [{ required: true, message: '请选择开始时间', trigger: 'change' }],
  endTime: [{ required: true, message: '请选择结束时间', trigger: 'change' }]
}

const normalize = (payload) => {
  if (Array.isArray(payload)) return payload
  return payload?.schedules || payload?.list || []
}

const loadSchedules = async () => {
  loading.value = true
  try {
    let res
    if (filter.doctorId && filter.date) {
      res = await scheduleAPI.listByDoctorAndDate(filter.doctorId, filter.date)
    } else if (filter.doctorId) {
      res = await scheduleAPI.listByDoctor(filter.doctorId)
    } else if (filter.date) {
      res = await scheduleAPI.listByDate(filter.date)
    } else {
      res = await scheduleAPI.listAll({ page: pagination.page, pageSize: pagination.pageSize })
      // 分页列表：data 为 {list, total, page, pageSize}
      const data = res.data || {}
      schedules.value = data.list || []
      pagination.total = data.total || 0
      pagination.page = data.page || pagination.page
      pagination.pageSize = data.pageSize || pagination.pageSize
      return
    }
    // 按条件筛选返回纯数组
    schedules.value = normalize(res.data)
    pagination.total = schedules.value.length
  } catch (e) {
    ElMessage.error(e.message || '加载排班失败')
  } finally {
    loading.value = false
  }
}

const loadDoctors = async () => {
  try {
    const res = await doctorAPI.getDoctors({ page: 1, pageSize: 100 })
    const data = res.data || {}
    doctors.value = data.doctors || data.list || []
  } catch (e) {
    doctors.value = []
  }
}

const resetFilter = () => {
  filter.doctorId = null
  filter.date = ''
  pagination.page = 1
  loadSchedules()
}

const handleSizeChange = () => {
  pagination.page = 1
  loadSchedules()
}

const openCreate = () => {
  Object.assign(form, { id: 0, doctorId: null, date: '', startTime: '', endTime: '', available: 10, status: 1 })
  dialogVisible.value = true
}

const openEdit = (row) => {
  Object.assign(form, {
    id: row.id,
    doctorId: row.doctorId,
    date: row.date,
    startTime: row.startTime,
    endTime: row.endTime,
    available: row.available,
    status: row.status
  })
  dialogVisible.value = true
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (form.id) {
      await scheduleAPI.update(form.id, { status: form.status, available: form.available })
      ElMessage.success('修改成功')
    } else {
      await scheduleAPI.create({
        doctorId: form.doctorId,
        date: form.date,
        startTime: form.startTime,
        endTime: form.endTime,
        available: form.available,
        status: form.status
      })
      ElMessage.success('新增成功')
    }
    dialogVisible.value = false
    loadSchedules()
  } catch (e) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm('确认删除该排班吗？', '提示', { type: 'warning' })
    await scheduleAPI.remove(row.id)
    ElMessage.success('删除成功')
    loadSchedules()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

onMounted(async () => {
  await loadDoctors()
  loadSchedules()
})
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

.page-header h1,
.filter-card {
  margin: 0;
}

.page-header h1 {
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
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
