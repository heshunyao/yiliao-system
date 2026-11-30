<template>
  <div class="dashboard-container">
    <!-- 统计卡片 -->
    <el-row :gutter="16">
      <el-col :span="8">
        <el-card class="stats-card">
          <div class="stats-content">
            <div class="stats-icon bg-blue">
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-label">今日就诊数</div>
              <div class="stats-value">{{ todayVisitCount }}</div>
              <div class="stats-trend" :class="{ negative: visitGrowthRate < 0 }">
                <el-icon class="trend-icon">
                  <ArrowDown v-if="visitGrowthRate < 0" />
                  <ArrowUp v-else />
                </el-icon>
                <span>较昨日{{ formatGrowth(visitGrowthRate) }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stats-card">
          <div class="stats-content">
            <div class="stats-icon bg-green">
              <el-icon><User /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-label">医生总数</div>
              <div class="stats-value">{{ doctorTotal }}</div>
              <div class="stats-trend">
                <el-icon class="trend-icon positive"><ArrowUp /></el-icon>
                <span>本月新增 {{ doctorNewThisMonth }} 人</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stats-card">
          <div class="stats-content">
            <div class="stats-icon bg-orange">
              <el-icon><Wallet /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-label">今日收入</div>
              <div class="stats-value">{{ formatAmount(todayIncome) }}</div>
              <div class="stats-trend" :class="{ negative: incomeGrowthRate < 0 }">
                <el-icon class="trend-icon">
                  <ArrowDown v-if="incomeGrowthRate < 0" />
                  <ArrowUp v-else />
                </el-icon>
                <span>较昨日{{ formatGrowth(incomeGrowthRate) }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <!-- 近期就诊记录 -->
    <el-row style="margin-top: 24px">
      <el-col :span="24">
        <el-card class="data-card">
          <template #header>
            <div class="card-header">
              <div class="header-left">
                <el-icon class="header-icon"><Calendar /></el-icon>
                <span class="header-title">近期就诊记录</span>
              </div>
              <el-button type="primary" size="small" @click="goToVisits">查看全部</el-button>
            </div>
          </template>
          <el-table 
            :data="recentVisits" 
            style="width: 100%"
            stripe
            border
            highlight-current-row
          >
            <el-table-column prop="visitNo" label="就诊号" width="180" align="center"></el-table-column>
            <el-table-column prop="patientName" label="患者姓名" width="120" align="center"></el-table-column>
            <el-table-column prop="doctorName" label="医生" width="120" align="center"></el-table-column>
            <el-table-column prop="departmentName" label="科室" width="150" align="center"></el-table-column>
            <el-table-column prop="visitDate" label="就诊日期" width="180" align="center"></el-table-column>
            <el-table-column prop="statusName" label="状态" width="120" align="center">
              <template #default="scope">
                <el-tag :type="getStatusType(scope.row.status)" size="small">
                  {{ scope.row.statusName }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Calendar, User, Wallet, ArrowUp, ArrowDown } from '@element-plus/icons-vue'
import { visitAPI } from '../api/visit'
import { doctorAPI } from '../api/doctor'
import { paymentAPI } from '../api/payment'

const router = useRouter()
const todayVisitCount = ref(0)
const visitGrowthRate = ref(0)
const doctorTotal = ref(0)
const doctorNewThisMonth = ref(0)
const todayIncome = ref(0)
const incomeGrowthRate = ref(0)
const recentVisits = ref([])

const goToVisits = () => {
  router.push('/visits')
}

const formatAmount = (value) => {
  return `¥${Number(value || 0).toLocaleString('zh-CN', { maximumFractionDigits: 2 })}`
}

const formatGrowth = (rate) => {
  if (!rate) return '持平 0%'
  return `${rate > 0 ? '增长' : '下降'} ${Math.abs(rate)}%`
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

const loadDashboardData = async () => {
  try {
    const [visitStatsRes, doctorStatsRes, paymentStatsRes, visitListRes] = await Promise.all([
      visitAPI.getVisitStats(),
      doctorAPI.getDoctorStats(),
      paymentAPI.getPaymentStats(),
      visitAPI.listVisits({ page: 1, pageSize: 5 })
    ])

    if (visitStatsRes) {
      todayVisitCount.value = visitStatsRes.data.todayCount
      visitGrowthRate.value = visitStatsRes.data.growthRate
    }

    if (doctorStatsRes) {
      doctorTotal.value = doctorStatsRes.data.total
      doctorNewThisMonth.value = doctorStatsRes.data.newThisMonth
    }

    if (paymentStatsRes) {
      todayIncome.value = paymentStatsRes.data.todayIncome
      incomeGrowthRate.value = paymentStatsRes.data.growthRate
    }

    if (visitListRes) {
      recentVisits.value = visitListRes.data.list || visitListRes.data.items || []
    }
  } catch (error) {
    console.error('加载仪表盘数据失败:', error)
  }
}

onMounted(() => {
  loadDashboardData()
})
</script>

<style scoped>
.dashboard-container {
  padding: 0;
}

/* 统计卡片样式 */
.stats-card {
  height: 140px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.09);
  border: 1px solid #e8e8e8;
}

.stats-content {
  display: flex;
  align-items: center;
  height: 100%;
  padding: 20px;
}

.stats-icon {
  width: 64px;
  height: 64px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  margin-right: 24px;
}

.bg-blue {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.bg-green {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
}

.bg-orange {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  color: white;
}

.stats-info {
  flex: 1;
}

.stats-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 8px;
}

.stats-value {
  font-size: 32px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}

.stats-trend {
  font-size: 12px;
  color: #67c23a;
  display: flex;
  align-items: center;
  gap: 4px;
}

.stats-trend.negative {
  color: #f56c6c;
}

.trend-icon {
  font-size: 14px;
}

/* 数据卡片样式 */
.data-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.09);
  border: 1px solid #e8e8e8;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.header-icon {
  font-size: 18px;
  color: #1890ff;
}

.header-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}
</style>
