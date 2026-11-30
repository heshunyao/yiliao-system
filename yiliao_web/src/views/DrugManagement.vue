<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Box /></el-icon>
        <h1>药品与库存管理</h1>
      </div>
      <div>
        <el-button @click="loadLowStocks"><el-icon><Warning /></el-icon>低库存预警</el-button>
        <el-button type="primary" @click="openCreate"><el-icon><Plus /></el-icon>新增药品</el-button>
      </div>
    </div>

    <el-tabs v-model="activeTab">
      <el-tab-pane label="药品目录" name="drugs">
        <el-card class="data-card">
          <div class="toolbar">
            <el-input v-model="keyword" placeholder="药品名称 / 编码" clearable style="width: 240px" @keyup.enter="searchDrugs" />
            <el-button type="primary" @click="searchDrugs">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </div>

          <el-table v-loading="loading" :data="drugs" stripe border empty-text="暂无药品">
            <el-table-column prop="id" label="ID" width="70" align="center" />
            <el-table-column prop="name" label="药品名称" min-width="150" />
            <el-table-column prop="code" label="编码" width="130" align="center" />
            <el-table-column prop="spec" label="规格" width="120" align="center" />
            <el-table-column prop="unit" label="单位" width="80" align="center" />
            <el-table-column label="单价" width="100" align="center">
              <template #default="{ row }">{{ formatMoney(row.price) }}</template>
            </el-table-column>
            <el-table-column label="库存" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="row.stock > 0 ? 'success' : 'danger'" size="small">{{ row.stock ?? 0 }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="90" align="center">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                  {{ row.status === 1 ? '正常' : '停用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="230" align="center">
              <template #default="{ row }">
                <el-button type="primary" link @click="openEdit(row)">编辑</el-button>
                <el-button type="warning" link @click="openStock(row)">出入库</el-button>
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
              @current-change="loadDrugs"
            />
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="库存明细" name="stocks">
        <el-card class="data-card">
          <el-table v-loading="stockLoading" :data="stocks" stripe border empty-text="暂无库存记录">
            <el-table-column label="药品" min-width="160">
              <template #default="{ row }">{{ row.drug?.name || `药品#${row.drugId}` }}</template>
            </el-table-column>
            <el-table-column label="规格" width="120" align="center">
              <template #default="{ row }">{{ row.drug?.spec || '-' }}</template>
            </el-table-column>
            <el-table-column prop="quantity" label="当前库存" width="110" align="center" />
            <el-table-column prop="minStock" label="预警阈值" width="110" align="center" />
            <el-table-column label="状态" width="110" align="center">
              <template #default="{ row }">
                <el-tag :type="row.quantity <= row.minStock ? 'danger' : 'success'" size="small">
                  {{ row.quantity <= row.minStock ? '库存偏低' : '正常' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="最后操作时间" min-width="180" align="center">
              <template #default="{ row }">{{ formatDate(row.lastStock) }}</template>
            </el-table-column>
          </el-table>

          <div class="pagination-container">
            <el-pagination
              v-model:current-page="stockPagination.page"
              v-model:page-size="stockPagination.pageSize"
              :total="stockPagination.total"
              layout="prev, pager, next, jumper, ->, total"
              @current-change="loadStocks"
            />
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 药品编辑 -->
    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑药品' : '新增药品'" width="560px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="药品名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="药品编码" prop="code">
          <el-input v-model="form.code" :disabled="Boolean(form.id)" />
        </el-form-item>
        <el-form-item label="规格">
          <el-input v-model="form.spec" placeholder="如：0.25g*24片" />
        </el-form-item>
        <el-form-item label="单位" prop="unit">
          <el-input v-model="form.unit" placeholder="如：盒" />
        </el-form-item>
        <el-form-item label="单价" prop="price">
          <el-input-number v-model="form.price" :min="0" :precision="2" :step="0.1" />
        </el-form-item>
        <el-form-item label="生产厂家">
          <el-input v-model="form.manufacturer" />
        </el-form-item>
        <el-form-item label="药品类型">
          <el-input v-model="form.type" placeholder="如：处方药" />
        </el-form-item>
        <el-form-item v-if="form.id" label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">正常</el-radio>
            <el-radio :value="0">停用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 出入库 -->
    <el-dialog v-model="stockDialogVisible" title="药品出入库" width="460px">
      <el-form label-width="90px">
        <el-form-item label="药品">
          <el-input :model-value="stockForm.drugName" disabled />
        </el-form-item>
        <el-form-item label="操作类型">
          <el-radio-group v-model="stockForm.direction">
            <el-radio :value="1">入库</el-radio>
            <el-radio :value="-1">出库</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="数量">
          <el-input-number v-model="stockForm.quantity" :min="1" :max="9999" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stockDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleStockSubmit">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Box, Plus, Warning } from '@element-plus/icons-vue'
import { drugAPI } from '../api/drug'

const activeTab = ref('drugs')
const loading = ref(false)
const stockLoading = ref(false)
const submitting = ref(false)
const keyword = ref('')

const drugs = ref([])
const stocks = ref([])
const pagination = reactive({ page: 1, pageSize: 10, total: 0 })
const stockPagination = reactive({ page: 1, pageSize: 10, total: 0 })

const dialogVisible = ref(false)
const formRef = ref(null)
const form = reactive({
  id: 0,
  name: '',
  code: '',
  spec: '',
  unit: '',
  price: 0,
  manufacturer: '',
  type: '',
  status: 1
})

const stockDialogVisible = ref(false)
const stockForm = reactive({ drugId: 0, drugName: '', direction: 1, quantity: 10 })

const rules = {
  name: [{ required: true, message: '请输入药品名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入药品编码', trigger: 'blur' }],
  unit: [{ required: true, message: '请输入单位', trigger: 'blur' }],
  price: [{ required: true, message: '请输入单价', trigger: 'blur' }]
}

const formatMoney = (value) => `￥${Number(value || 0).toFixed(2)}`
const formatDate = (value) => (value ? String(value).replace('T', ' ').slice(0, 19) : '-')

const loadDrugs = async () => {
  loading.value = true
  try {
    const res = await drugAPI.list({ page: pagination.page, pageSize: pagination.pageSize })
    const data = res.data || {}
    drugs.value = data.list || []
    pagination.total = data.total || 0
  } catch (e) {
    ElMessage.error(e.message || '加载药品失败')
  } finally {
    loading.value = false
  }
}

const searchDrugs = async () => {
  if (!keyword.value) return loadDrugs()
  loading.value = true
  try {
    const res = await drugAPI.search(keyword.value, { page: 1, pageSize: pagination.pageSize })
    const data = res.data || {}
    drugs.value = data.list || []
    pagination.total = data.total || 0
    pagination.page = 1
  } catch (e) {
    ElMessage.error(e.message || '搜索药品失败')
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  keyword.value = ''
  pagination.page = 1
  loadDrugs()
}

const loadStocks = async () => {
  stockLoading.value = true
  try {
    const res = await drugAPI.listStocks({ page: stockPagination.page, pageSize: stockPagination.pageSize })
    const data = res.data || {}
    stocks.value = data.list || []
    stockPagination.total = data.total || 0
  } catch (e) {
    ElMessage.error(e.message || '加载库存失败')
  } finally {
    stockLoading.value = false
  }
}

const loadLowStocks = async () => {
  activeTab.value = 'stocks'
  stockLoading.value = true
  try {
    const res = await drugAPI.listLowStocks()
    const data = res.data
    stocks.value = Array.isArray(data) ? data : data?.list || []
    stockPagination.total = stocks.value.length
  } catch (e) {
    ElMessage.error(e.message || '加载低库存失败')
  } finally {
    stockLoading.value = false
  }
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadDrugs()
}

const openCreate = () => {
  Object.assign(form, { id: 0, name: '', code: '', spec: '', unit: '', price: 0, manufacturer: '', type: '', status: 1 })
  dialogVisible.value = true
}

const openEdit = (row) => {
  Object.assign(form, {
    id: row.id,
    name: row.name,
    code: row.code,
    spec: row.spec,
    unit: row.unit,
    price: row.price,
    manufacturer: row.manufacturer,
    type: row.type,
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
      await drugAPI.update(form.id, {
        name: form.name,
        spec: form.spec,
        unit: form.unit,
        price: form.price,
        manufacturer: form.manufacturer,
        type: form.type,
        status: form.status
      })
      ElMessage.success('修改成功')
    } else {
      await drugAPI.create({
        name: form.name,
        code: form.code,
        spec: form.spec,
        unit: form.unit,
        price: form.price,
        manufacturer: form.manufacturer,
        type: form.type
      })
      ElMessage.success('新增成功')
    }
    dialogVisible.value = false
    loadDrugs()
  } catch (e) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(`确认删除药品「${row.name}」吗？`, '提示', { type: 'warning' })
    await drugAPI.remove(row.id)
    ElMessage.success('删除成功')
    loadDrugs()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

const openStock = (row) => {
  stockForm.drugId = row.id
  stockForm.drugName = row.name
  stockForm.direction = 1
  stockForm.quantity = 10
  stockDialogVisible.value = true
}

const handleStockSubmit = async () => {
  submitting.value = true
  try {
    await drugAPI.updateStock({
      drugId: stockForm.drugId,
      quantity: stockForm.direction * stockForm.quantity
    })
    ElMessage.success('操作成功')
    stockDialogVisible.value = false
    loadDrugs()
    if (activeTab.value === 'stocks') loadStocks()
  } catch (e) {
    ElMessage.error(e.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'stocks' && stocks.value.length === 0) loadStocks()
})

onMounted(loadDrugs)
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

.toolbar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>
