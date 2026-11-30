<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><OfficeBuilding /></el-icon>
        <h1>科室管理</h1>
      </div>
      <div>
        <el-button @click="loadDepartments"><el-icon><Refresh /></el-icon>刷新</el-button>
        <el-button type="primary" @click="openCreate"><el-icon><Plus /></el-icon>新增科室</el-button>
      </div>
    </div>

    <el-card class="data-card">
      <el-table v-loading="loading" :data="list" stripe border empty-text="暂无数据">
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="name" label="科室名称" min-width="140" />
        <el-table-column prop="code" label="科室编码" width="140" align="center" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="order" label="排序" width="90" align="center" />
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="openEdit(row)">编辑</el-button>
            <el-button type="warning" link @click="toggleStatus(row)">
              {{ row.status === 1 ? '停用' : '启用' }}
            </el-button>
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
          @current-change="loadDepartments"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑科室' : '新增科室'" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="科室名称" prop="name">
          <el-input v-model="form.name" placeholder="如：内科" />
        </el-form-item>
        <el-form-item label="科室编码" prop="code">
          <el-input v-model="form.code" placeholder="如：NK" :disabled="Boolean(form.id)" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.order" :min="0" :max="999" />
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
import { OfficeBuilding, Plus, Refresh } from '@element-plus/icons-vue'
import { departmentAPI } from '../api/department'

const loading = ref(false)
const submitting = ref(false)
const list = ref([])
const pagination = reactive({ page: 1, pageSize: 10, total: 0 })

const dialogVisible = ref(false)
const formRef = ref(null)
const form = reactive({ id: 0, name: '', code: '', description: '', order: 0 })

const rules = {
  name: [{ required: true, message: '请输入科室名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入科室编码', trigger: 'blur' }]
}

const loadDepartments = async () => {
  loading.value = true
  try {
    const res = await departmentAPI.list({ page: pagination.page, pageSize: pagination.pageSize })
    const data = res.data || {}
    list.value = data.list || data.departments || []
    pagination.total = data.total || 0
  } catch (e) {
    ElMessage.error(e.message || '加载科室列表失败')
  } finally {
    loading.value = false
  }
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadDepartments()
}

const openCreate = () => {
  Object.assign(form, { id: 0, name: '', code: '', description: '', order: 0 })
  dialogVisible.value = true
}

const openEdit = (row) => {
  Object.assign(form, {
    id: row.id,
    name: row.name,
    code: row.code,
    description: row.description,
    order: row.order
  })
  dialogVisible.value = true
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (form.id) {
      await departmentAPI.update(form.id, {
        name: form.name,
        description: form.description,
        order: form.order
      })
      ElMessage.success('修改成功')
    } else {
      await departmentAPI.create({
        name: form.name,
        code: form.code,
        description: form.description,
        order: form.order
      })
      ElMessage.success('新增成功')
    }
    dialogVisible.value = false
    loadDepartments()
  } catch (e) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const toggleStatus = async (row) => {
  try {
    await departmentAPI.update(row.id, { status: row.status === 1 ? 0 : 1 })
    ElMessage.success('状态已更新')
    loadDepartments()
  } catch (e) {
    ElMessage.error(e.message || '更新状态失败')
  }
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(`确认删除科室「${row.name}」吗？`, '提示', { type: 'warning' })
    await departmentAPI.remove(row.id)
    ElMessage.success('删除成功')
    loadDepartments()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

onMounted(loadDepartments)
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

.data-card {
  border-radius: 8px;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>
