<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><Document /></el-icon>
        <h1>开具处方</h1>
      </div>
      <div>
        <el-button @click="resetForm">重置</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">
          <el-icon><Check /></el-icon>提交处方
        </el-button>
      </div>
    </div>

    <el-card class="data-card">
      <div class="section-title">
        <span class="section-bar"></span>
        <span>就诊信息</span>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-row :gutter="16">
          <el-col :span="16">
            <el-form-item label="就诊记录" prop="visitId">
              <el-select
                v-model="form.visitId"
                filterable
                remote
                clearable
                :remote-method="searchVisits"
                :loading="visitLoading"
                placeholder="输入患者姓名或就诊号搜索"
                style="width: 100%"
                @change="handleVisitChange"
              >
                <el-option
                  v-for="visit in visitOptions"
                  :key="visit.id"
                  :value="visit.id"
                  :label="`${visit.patientName}（${visit.visitNo}）`"
                >
                  <div class="visit-option">
                    <span class="visit-option__name">{{ visit.patientName }}</span>
                    <span class="visit-option__meta">
                      {{ visit.visitNo }} · {{ visit.departmentName || '未分科' }} ·
                      {{ formatDate(visit.visitDate) }}
                    </span>
                    <el-tag size="small" :type="visit.status === 2 ? 'success' : 'info'">
                      {{ visit.statusName }}
                    </el-tag>
                  </div>
                </el-option>
                <template #empty>
                  <p class="visit-empty">暂无待就诊/就诊中的记录</p>
                </template>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="开方医生">
              <el-input :model-value="selectedVisit?.doctorName || ''" placeholder="选择就诊记录后自动带出" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <div v-if="selectedVisit" class="visit-summary">
          <div class="summary-item">
            <span>患者</span>
            <strong>{{ selectedVisit.patientName }}</strong>
          </div>
          <div class="summary-item">
            <span>就诊号</span>
            <strong>{{ selectedVisit.visitNo }}</strong>
          </div>
          <div class="summary-item">
            <span>科室</span>
            <strong>{{ selectedVisit.departmentName || '-' }}</strong>
          </div>
          <div class="summary-item">
            <span>就诊时间</span>
            <strong>{{ formatDate(selectedVisit.visitDate) }} {{ selectedVisit.visitTime || '' }}</strong>
          </div>
        </div>

        <el-form-item label="诊断" prop="diagnosis">
          <el-input v-model="form.diagnosis" type="textarea" :rows="2" placeholder="请输入诊断结论" />
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="data-card items-card">
      <div class="items-header">
        <span class="items-title">药品明细</span>
        <el-button type="primary" plain size="small" @click="addItem">
          <el-icon><Plus /></el-icon>添加药品
        </el-button>
      </div>

      <el-table :data="form.items" border stripe empty-text="请添加药品">
        <el-table-column label="药品" min-width="240">
          <template #default="{ row }">
            <el-select
              v-model="row.drugId"
              placeholder="选择药品"
              filterable
              style="width: 100%"
              @change="(val) => handleDrugChange(row, val)"
            >
              <el-option
                v-for="drug in drugs"
                :key="drug.id"
                :label="`${drug.name} ${drug.spec || ''}（库存 ${drug.stock ?? 0}）`"
                :value="drug.id"
                :disabled="drug.status !== 1"
              />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="单价" width="110" align="center">
          <template #default="{ row }">{{ formatMoney(row.unitPrice) }}</template>
        </el-table-column>
        <el-table-column label="数量" width="140" align="center">
          <template #default="{ row }">
            <el-input-number v-model="row.quantity" :min="1" :max="999" size="small" @change="recalc" />
          </template>
        </el-table-column>
        <el-table-column label="用法用量" min-width="180">
          <template #default="{ row }">
            <el-input v-model="row.usage" placeholder="如：每日3次，每次1片" />
          </template>
        </el-table-column>
        <el-table-column label="小计" width="110" align="center">
          <template #default="{ row }">{{ formatMoney(row.unitPrice * row.quantity) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ $index }">
            <el-button type="danger" link @click="removeItem($index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="total-bar">
        合计金额：<span class="total-amount">{{ formatMoney(totalAmount) }}</span>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Check, Document, Plus } from '@element-plus/icons-vue'
import { prescriptionAPI } from '../api/prescription'
import { visitAPI } from '../api/visit'
import { drugAPI } from '../api/drug'

const router = useRouter()
const submitting = ref(false)
const formRef = ref(null)
const drugs = ref([])

// 可开方的就诊记录（已挂号 / 就诊中）
const visitOptions = ref([])
const visitLoading = ref(false)
const selectedVisit = ref(null)

const form = reactive({
  visitId: null,
  diagnosis: '',
  items: []
})

const rules = {
  visitId: [{ required: true, message: '请选择就诊记录', trigger: 'change' }],
  diagnosis: [{ required: true, message: '请输入诊断结论', trigger: 'blur' }]
}

const totalAmount = computed(() =>
  form.items.reduce((sum, item) => sum + Number(item.unitPrice || 0) * Number(item.quantity || 0), 0)
)

const formatMoney = (value) => `￥${Number(value || 0).toFixed(2)}`
const formatDate = (value) => (value ? String(value).slice(0, 10) : '-')

// 就诊记录检索：按患者姓名/就诊号模糊搜索，仅保留待就诊与就诊中
const searchVisits = async (keyword = '') => {
  visitLoading.value = true
  try {
    const query = { keyword: keyword.trim(), page: 1, pageSize: 20 }
    const [registered, inProgress] = await Promise.all([
      visitAPI.listVisits({ ...query, status: 1 }),
      visitAPI.listVisits({ ...query, status: 2 })
    ])
    const list = [...(registered.data?.list || []), ...(inProgress.data?.list || [])]
    visitOptions.value = list.sort((a, b) => String(b.visitDate).localeCompare(String(a.visitDate)))
  } catch (e) {
    visitOptions.value = []
  } finally {
    visitLoading.value = false
  }
}

const handleVisitChange = (visitId) => {
  const visit = visitOptions.value.find((item) => item.id === visitId) || null
  selectedVisit.value = visit
  if (visit?.diagnosis && !form.diagnosis) {
    form.diagnosis = visit.diagnosis
  }
}

const loadDrugs = async () => {
  try {
    const res = await drugAPI.list({ page: 1, pageSize: 100 })
    drugs.value = res.data?.list || []
  } catch (e) {
    drugs.value = []
  }
}

const addItem = () => {
  form.items.push({ drugId: null, quantity: 1, unitPrice: 0, usage: '' })
}

const removeItem = (index) => {
  form.items.splice(index, 1)
}

const handleDrugChange = (row, drugId) => {
  const drug = drugs.value.find((item) => item.id === drugId)
  row.unitPrice = drug ? Number(drug.price || 0) : 0
}

const recalc = () => {
  // 计算属性会实时更新，此处保留用于触发视图刷新
}

const resetForm = () => {
  form.visitId = null
  form.diagnosis = ''
  form.items = []
  selectedVisit.value = null
  formRef.value?.clearValidate()
  searchVisits()
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  if (!selectedVisit.value) {
    ElMessage.warning('请选择就诊记录')
    return
  }
  if (!selectedVisit.value.doctorId) {
    ElMessage.warning('该就诊记录未关联接诊医生，无法开具处方')
    return
  }
  if (form.items.length === 0) {
    ElMessage.warning('请至少添加一种药品')
    return
  }
  if (form.items.some((item) => !item.drugId)) {
    ElMessage.warning('请为每一行选择药品')
    return
  }

  submitting.value = true
  try {
    await prescriptionAPI.createPrescription({
      patientId: selectedVisit.value.patientId,
      doctorId: selectedVisit.value.doctorId,
      visitId: selectedVisit.value.id,
      diagnosis: form.diagnosis,
      items: form.items.map((item) => ({
        drugId: item.drugId,
        quantity: item.quantity,
        usage: item.usage
      }))
    })
    ElMessage.success('处方开具成功')
    router.push('/prescriptions')
  } catch (e) {
    ElMessage.error(e.message || '处方开具失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  searchVisits()
  loadDrugs()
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
  color: var(--medical-primary);
}

.page-header h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--medical-text);
}

.data-card {
  border-radius: 10px;
}

.items-card {
  margin-top: 16px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 18px;
  font-size: 15px;
  font-weight: 600;
  color: var(--medical-text);
}

.section-bar {
  width: 4px;
  height: 16px;
  border-radius: 4px;
  background: linear-gradient(180deg, #1677ff, #41b3ff);
}

.visit-summary {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px 20px;
  padding: 14px 16px;
  margin: 0 0 18px 0;
  background: #f7faff;
  border: 1px solid #e8f1ff;
  border-radius: 10px;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.summary-item span {
  font-size: 12px;
  color: var(--medical-text-muted);
}

.summary-item strong {
  font-size: 14px;
  font-weight: 600;
  color: var(--medical-text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.visit-option {
  display: flex;
  align-items: center;
  gap: 10px;
}

.visit-option__name {
  font-weight: 600;
  color: var(--medical-text);
}

.visit-option__meta {
  flex: 1;
  font-size: 12px;
  color: var(--medical-text-muted);
}

.visit-empty {
  padding: 12px 0;
  text-align: center;
  font-size: 13px;
  color: var(--medical-text-muted);
}

.items-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.items-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--medical-text);
}

.total-bar {
  margin-top: 16px;
  text-align: right;
  font-size: 15px;
  color: var(--medical-text-secondary);
}

.total-amount {
  font-size: 20px;
  font-weight: 600;
  color: #f04438;
}
</style>
