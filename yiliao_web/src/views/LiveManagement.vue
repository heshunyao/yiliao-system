<template>
  <div class="page">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="header-icon"><VideoCamera /></el-icon>
        <h1>健康直播</h1>
        <el-tag v-if="stats.living > 0" type="danger" effect="dark" size="small" round>
          {{ stats.living }} 场直播中
        </el-tag>
      </div>
      <div>
        <el-button @click="loadLives"><el-icon><Refresh /></el-icon>刷新</el-button>
        <el-button v-if="canManage" type="primary" @click="openCreate">
          <el-icon><Plus /></el-icon>新建直播
        </el-button>
      </div>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" @submit.prevent>
        <el-form-item label="状态">
          <el-select v-model="query.status" style="width: 140px" @change="handleSearch">
            <el-option label="全部" :value="-1" />
            <el-option label="未开播" :value="0" />
            <el-option label="直播中" :value="1" />
            <el-option label="已结束" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input
            v-model="query.keyword"
            placeholder="标题 / 医生姓名"
            clearable
            style="width: 220px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="data-card">
      <el-table v-loading="loading" :data="liveList" stripe border empty-text="暂无直播">
        <el-table-column prop="id" label="ID" width="70" align="center" />
        <el-table-column prop="title" label="直播标题" min-width="200" show-overflow-tooltip />
        <el-table-column prop="doctorName" label="主讲医生" width="120" align="center" />
        <el-table-column prop="department" label="科室" width="130" align="center" />
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ row.statusName }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="录播" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="recordingTagType(row.recordingStatus)" size="small">
              {{ row.recordingStatusName }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="计划开播" width="160" align="center">
          <template #default="{ row }">{{ formatTime(row.scheduledAt) }}</template>
        </el-table-column>
        <el-table-column label="实际开播" width="160" align="center">
          <template #default="{ row }">{{ formatTime(row.startedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="300" align="center" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="openPlay(row)">观看</el-button>
            <el-button v-if="row.recordingUrl" type="success" link @click="openReplay(row)">回放</el-button>
            <template v-if="canManage">
              <el-button v-if="row.status !== 1" type="success" link @click="handleStart(row)">开播</el-button>
              <el-button v-else type="warning" link @click="handleStop(row)">下播</el-button>
              <el-button type="primary" link @click="openEdit(row)">编辑</el-button>
              <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
            </template>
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
          @current-change="loadLives"
        />
      </div>
    </el-card>

    <!-- 新建 / 编辑 -->
    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑直播' : '新建直播'" width="600px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="直播标题" prop="title">
          <el-input v-model="form.title" maxlength="200" show-word-limit placeholder="例如：高血压的日常管理" />
        </el-form-item>
        <el-form-item label="主讲医生" prop="doctorId">
          <el-select
            v-model="form.doctorId"
            placeholder="请选择医生"
            style="width: 100%"
            :disabled="Boolean(form.id)"
            @change="handleDoctorChange"
          >
            <el-option v-for="doc in doctors" :key="doc.id" :label="`${doc.name}（${doc.title || '医师'}）`" :value="doc.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="科室">
          <el-input v-model="form.department" placeholder="选择医生后自动填充" />
        </el-form-item>
        <el-form-item label="封面地址">
          <el-input v-model="form.cover" placeholder="http(s)://... 封面图地址，可留空" />
        </el-form-item>
        <el-form-item label="计划开播">
          <el-date-picker
            v-model="form.scheduledAt"
            type="datetime"
            placeholder="选择计划开播时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DD HH:mm"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="直播简介">
          <el-input v-model="form.intro" type="textarea" :rows="4" maxlength="500" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 观看 / 回放 -->
    <el-dialog
      v-model="playVisible"
      :title="playInfo?.title || '直播观看'"
      width="820px"
      destroy-on-close
      @closed="destroyPlayer"
    >
      <div class="player-wrapper">
        <video ref="videoRef" class="player" controls autoplay muted playsinline @error="onVideoError" />
        <div v-if="!playInfo?.hlsUrl && !playInfo?.recordingUrl" class="player-placeholder">
          <el-icon :size="42"><VideoCamera /></el-icon>
          <p>{{ playInfo?.statusName || '未开播' }}</p>
          <span>{{ emptyHint }}</span>
        </div>
        <div v-else-if="playError" class="player-placeholder">
          <el-icon :size="42"><VideoCamera /></el-icon>
          <p>暂无画面</p>
          <span>{{ playError }}</span>
        </div>
      </div>
      <div class="play-meta">
        <el-tag :type="statusTagType(playInfo?.status)" size="small">{{ playInfo?.statusName }}</el-tag>
        <span>主讲：{{ playInfo?.doctorName || '-' }}</span>
        <span v-if="playInfo?.recordingUrl" class="play-url">录播：{{ playInfo.recordingUrl }}</span>
        <span v-else-if="playInfo?.hlsUrl" class="play-url">{{ playInfo.hlsUrl }}</span>
      </div>
    </el-dialog>

    <!-- 开播推流信息 -->
    <el-dialog v-model="pushVisible" title="推流信息" width="640px">
      <el-alert
        title="请使用 OBS / 手机推流软件，把「服务器」和「推流码」分别填入对应位置，推流成功后观众即可观看。"
        type="info"
        :closable="false"
        show-icon
        class="push-alert"
      />
      <el-form label-width="90px">
        <el-form-item label="服务器">
          <el-input :model-value="pushServerUrl" readonly>
            <template #append>
              <el-button @click="copyText(pushServerUrl)">复制</el-button>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="推流码">
          <el-input :model-value="pushStreamKey" readonly>
            <template #append>
              <el-button @click="copyText(pushStreamKey)">复制</el-button>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="播放地址">
          <el-input :model-value="pushInfo.hlsUrl" readonly>
            <template #append>
              <el-button @click="copyText(pushInfo.hlsUrl)">复制</el-button>
            </template>
          </el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="pushVisible = false">知道了</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, VideoCamera } from '@element-plus/icons-vue'
import { liveAPI } from '../api/live'
import { doctorAPI } from '../api/doctor'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
const canManage = computed(() => ['admin', 'doctor'].includes(authStore.roleName))

const loading = ref(false)
const submitting = ref(false)
const liveList = ref([])
const doctors = ref([])
const stats = reactive({ total: 0, living: 0, upcoming: 0 })

const query = reactive({ status: -1, keyword: '' })
const pagination = reactive({ page: 1, pageSize: 10, total: 0 })

const dialogVisible = ref(false)
const formRef = ref(null)
const form = reactive({
  id: 0,
  title: '',
  doctorId: null,
  department: '',
  cover: '',
  scheduledAt: '',
  intro: ''
})

const rules = {
  title: [{ required: true, message: '请输入直播标题', trigger: 'blur' }],
  doctorId: [{ required: true, message: '请选择主讲医生', trigger: 'change' }]
}

const playVisible = ref(false)
const playInfo = ref(null)
const playError = ref('')
const videoRef = ref(null)
let hlsInstance = null

const pushVisible = ref(false)
const pushInfo = reactive({ pushUrl: '', hlsUrl: '' })

// 推流地址拆分为「服务器」与「推流码」，方便直接填入 OBS
const pushServerUrl = computed(() => {
  const url = pushInfo.pushUrl || ''
  return url.slice(0, url.lastIndexOf('/')) || url
})
const pushStreamKey = computed(() => {
  const url = pushInfo.pushUrl || ''
  return url.slice(url.lastIndexOf('/') + 1)
})

const statusTagType = (status) => {
  if (status === 1) return 'danger'
  if (status === 2) return 'info'
  return 'success'
}

const recordingTagType = (status) => {
  if (status === 2) return 'success'
  if (status === 1) return 'danger'
  if (status === 3) return 'warning'
  return 'info'
}

const formatTime = (value) => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const loadLives = async () => {
  loading.value = true
  try {
    const res = await liveAPI.listLives({
      status: query.status,
      keyword: query.keyword,
      page: pagination.page,
      pageSize: pagination.pageSize
    })
    const data = res.data || {}
    liveList.value = data.list || []
    pagination.total = data.total || 0
  } catch (e) {
    ElMessage.error(e.message || '加载直播列表失败')
  } finally {
    loading.value = false
  }
}

const loadStats = async () => {
  try {
    const res = await liveAPI.getStats()
    Object.assign(stats, res.data || {})
  } catch (e) {
    // 统计失败不影响列表展示
  }
}

const loadDoctors = async () => {
  try {
    const res = await doctorAPI.getDoctors({ page: 1, pageSize: 100 })
    const data = res.data || {}
    doctors.value = data.list || data.doctors || []
  } catch (e) {
    doctors.value = []
  }
}

const handleSearch = () => {
  pagination.page = 1
  loadLives()
}

const handleReset = () => {
  query.status = -1
  query.keyword = ''
  pagination.page = 1
  loadLives()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadLives()
}

const resetForm = () => {
  Object.assign(form, { id: 0, title: '', doctorId: null, department: '', cover: '', scheduledAt: '', intro: '' })
}

const openCreate = () => {
  resetForm()
  dialogVisible.value = true
}

const openEdit = (row) => {
  Object.assign(form, {
    id: row.id,
    title: row.title,
    doctorId: row.doctorId,
    department: row.department,
    cover: row.cover,
    scheduledAt: row.scheduledAt ? formatTime(row.scheduledAt) : '',
    intro: row.intro
  })
  dialogVisible.value = true
}

const handleDoctorChange = (doctorId) => {
  const doctor = doctors.value.find((item) => item.id === doctorId)
  if (doctor) {
    form.department = doctor.department || ''
  }
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (form.id) {
      await liveAPI.updateLive(form.id, {
        title: form.title,
        department: form.department,
        cover: form.cover,
        intro: form.intro,
        scheduledAt: form.scheduledAt
      })
      ElMessage.success('修改成功')
    } else {
      const doctor = doctors.value.find((item) => item.id === form.doctorId)
      await liveAPI.createLive({
        title: form.title,
        doctorId: form.doctorId,
        doctorName: doctor?.name || '',
        department: form.department,
        cover: form.cover,
        intro: form.intro,
        scheduledAt: form.scheduledAt
      })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadLives()
    loadStats()
  } catch (e) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleStart = async (row) => {
  try {
    const res = await liveAPI.startLive(row.id)
    pushInfo.pushUrl = res.data?.pushUrl || ''
    pushInfo.hlsUrl = res.data?.hlsUrl || ''
    pushVisible.value = true
    loadLives()
    loadStats()
  } catch (e) {
    ElMessage.error(e.message || '开播失败')
  }
}

const handleStop = async (row) => {
  try {
    await ElMessageBox.confirm(`确认结束直播「${row.title}」吗？`, '提示', { type: 'warning' })
    await liveAPI.stopLive(row.id)
    ElMessage.success('已结束直播')
    loadLives()
    loadStats()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '下播失败')
  }
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(`确认删除直播「${row.title}」吗？`, '提示', { type: 'warning' })
    await liveAPI.deleteLive(row.id)
    ElMessage.success('删除成功')
    loadLives()
    loadStats()
  } catch (e) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

const destroyPlayer = () => {
  if (hlsInstance) {
    hlsInstance.destroy()
    hlsInstance = null
  }
  if (videoRef.value) {
    videoRef.value.pause()
    videoRef.value.removeAttribute('src')
    videoRef.value.load()
  }
  playError.value = ''
}

// 未开播 / 已结束且无录播时的提示
const emptyHint = computed(() => {
  if (playInfo.value?.status === 2) return '本场直播已结束，未生成录播'
  if (playInfo.value?.status === 0) return '直播尚未开始，请稍后再来'
  return '直播开始后可观看'
})

const onVideoError = () => {
  if (playInfo.value?.recordingUrl) {
    playError.value = '录播加载失败，请稍后重试'
    return
  }
  playError.value = '主播尚未推流或推流已中断'
}

const attachPlayer = async (source) => {
  if (!videoRef.value) return
  playError.value = ''

  // 已结束的直播直接播放录播文件
  if (playInfo.value?.recordingUrl && !playInfo.value?.hlsUrl) {
    videoRef.value.src = playInfo.value.recordingUrl
    return
  }

  if (!source) return

  if (videoRef.value.canPlayType('application/vnd.apple.mpegurl')) {
    videoRef.value.src = source
    return
  }

  // 按需加载 hls.js，避免影响其他页面的首屏体积
  const { default: Hls } = await import('hls.js')
  if (!Hls.isSupported()) return

  hlsInstance = new Hls({ liveDurationInfinity: true })
  hlsInstance.on(Hls.Events.ERROR, (event, data) => {
    if (!data.fatal) return
    playError.value =
      data.type === Hls.ErrorTypes.NETWORK_ERROR
        ? '主播尚未推流或推流已中断'
        : '播放失败，请稍后重试'
    // 网络类错误自动重试，主播开始推流后即可恢复
    if (data.type === Hls.ErrorTypes.NETWORK_ERROR) {
      setTimeout(() => hlsInstance && hlsInstance.startLoad(), 3000)
    }
  })
  hlsInstance.loadSource(source)
  hlsInstance.attachMedia(videoRef.value)
}

const openPlay = async (row) => {
  playError.value = ''
  try {
    const res = await liveAPI.getPlayInfo(row.id)
    playInfo.value = res.data
    playVisible.value = true
    await nextTick()
    attachPlayer(res.data?.hlsUrl)
  } catch (e) {
    ElMessage.error(e.message || '获取播放地址失败')
  }
}

const openReplay = async (row) => {
  playError.value = ''
  playInfo.value = {
    title: row.title,
    doctorName: row.doctorName,
    status: row.status,
    statusName: '录播回放',
    recordingUrl: row.recordingUrl
  }
  playVisible.value = true
  await nextTick()
  attachPlayer('')
}

const copyText = async (text) => {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch (e) {
    ElMessage.warning('复制失败，请手动选择复制')
  }
}

onMounted(() => {
  loadLives()
  loadStats()
  if (canManage.value) {
    loadDoctors()
  }
})

onBeforeUnmount(() => {
  destroyPlayer()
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
  color: #e6a23c;
}

.page-header h1 {
  margin: 0;
  font-size: 22px;
  color: #303133;
}

.filter-card {
  margin-bottom: 16px;
  border-radius: 8px;
}

.filter-card :deep(.el-form-item) {
  margin-bottom: 0;
}

.data-card {
  border-radius: 8px;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

.player-wrapper {
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  background: #000;
  border-radius: 6px;
  overflow: hidden;
}

.player {
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: #000;
}

.player-placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: #bfcbd9;
}

.player-placeholder p {
  margin: 0;
  font-size: 16px;
}

.player-placeholder span {
  font-size: 12px;
  color: #909399;
}

.play-meta {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 12px;
  font-size: 13px;
  color: #606266;
}

.play-url {
  color: #909399;
  word-break: break-all;
}

.push-alert {
  margin-bottom: 16px;
}
</style>
