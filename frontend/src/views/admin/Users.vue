<template>
  <div class="users-page">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="用户列表" name="users">
        <div v-if="hasUserScope" class="scope-banner">
          <div class="scope-text">
            <strong>当前定位：</strong>
            <span>{{ userScopeText }}</span>
          </div>
          <div class="scope-actions">
            <el-button link type="primary" @click="openUserVerificationHistory()">查看该用户验证记录</el-button>
            <el-button link @click="clearUserScope">清除定位</el-button>
          </div>
        </div>

        <el-table :data="users" v-loading="loading" style="width: 100%" :row-class-name="getUserRowClassName">
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="username" label="用户名" min-width="140" />
          <el-table-column prop="email" label="邮箱" min-width="220" show-overflow-tooltip />
          <el-table-column prop="nickname" label="昵称" min-width="120" />
          <el-table-column label="邮箱验证" width="90">
            <template #default="{ row }">
              <el-tag :type="row.email_verified ? 'success' : 'warning'">
                {{ row.email_verified ? '已验证' : '未验证' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="角色" width="90">
            <template #default="{ row }">
              <el-tag :type="row.role === 'admin' ? 'danger' : 'primary'">
                {{ row.role === 'admin' ? '管理员' : '用户' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80">
            <template #default="{ row }">
              <el-tag :type="row.status === 1 ? 'success' : 'info'">
                {{ row.status === 1 ? '正常' : '禁用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="注册时间" width="120">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="170" fixed="right">
            <template #default="{ row }">
              <el-button type="primary" link @click="openUserVerificationHistory(row)">验证记录</el-button>
              <el-button type="danger" link @click="deleteUser(row.id)" :disabled="row.role === 'admin'">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="邮箱验证记录" name="verification">
        <div v-if="hasUserScope" class="scope-banner">
          <div class="scope-text">
            <strong>当前定位：</strong>
            <span>{{ userScopeText }}</span>
          </div>
          <div class="scope-actions">
            <el-button link type="primary" @click="openUserListScope">查看用户列表</el-button>
            <el-button link @click="clearUserScope">清除定位</el-button>
          </div>
        </div>

        <div class="toolbar">
          <el-select v-model="verificationAuditState" class="filter-select" @change="handleVerificationFilterChange">
            <el-option
              v-for="option in verificationAuditStateOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <el-button :loading="cleaningVerificationRecords" @click="cleanupVerificationRecords">立即清理旧记录</el-button>
          <span class="toolbar-tip">审计注册验证和邮箱变更验证历史</span>
        </div>

        <el-table :data="verificationRecords" v-loading="loadingVerification" style="width: 100%">
          <el-table-column prop="id" label="记录ID" width="90" />
          <el-table-column prop="user_id" label="用户ID" width="80" />
          <el-table-column prop="username" label="用户名" min-width="140" />
          <el-table-column prop="email_masked" label="目标邮箱" min-width="220" show-overflow-tooltip />
          <el-table-column label="记录状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getAuditStateTagType(row.audit_state)">
                {{ getAuditStateLabel(row.audit_state) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="当前用户状态" width="140">
            <template #default="{ row }">
              <el-tag :type="getCurrentUserStateTagType(row.current_user_state)">
                {{ getCurrentUserStateLabel(row.current_user_state) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="170">
            <template #default="{ row }">
              {{ formatDateTime(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="过期时间" width="170">
            <template #default="{ row }">
              {{ formatDateTime(row.expires_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button
                v-if="canResendVerification(row)"
                type="primary"
                link
                @click="resendVerification(row)"
              >
                重发验证
              </el-button>
              <el-button
                v-if="canInvalidatePendingEmailChange(row)"
                type="warning"
                link
                @click="invalidatePendingEmailChange(row)"
              >
                作废变更
              </el-button>
              <el-button
                v-if="canLocateUser(row)"
                type="primary"
                link
                @click="goToUserContext(row)"
              >
                定位用户
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <div class="pagination" v-if="activeTab === 'users' && total > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="loadUsers"
      />
    </div>
    <div class="pagination" v-else-if="activeTab === 'verification' && verificationTotal > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="verificationTotal"
        layout="total, prev, pager, next"
        @current-change="loadVerificationRecords"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()

const activeTab = ref('users')
const loading = ref(false)
const loadingVerification = ref(false)
const cleaningVerificationRecords = ref(false)
const users = ref([])
const verificationRecords = ref([])
const currentPage = ref(1)
const pageSize = ref(15)
const total = ref(0)
const verificationTotal = ref(0)
const verificationAuditState = ref('')
const verificationAuditStateOptions = [
  { label: '全部记录', value: '' },
  { label: '待使用', value: 'pending' },
  { label: '已使用', value: 'used' },
  { label: '已过期', value: 'expired' }
]
const scopedUserID = ref(0)
const scopedUsername = ref('')
const hasUserScope = computed(() => scopedUserID.value > 0)
const userScopeText = computed(() => {
  if (scopedUserID.value <= 0) {
    return ''
  }
  if (scopedUsername.value) {
    return `${scopedUsername.value} (#${scopedUserID.value})`
  }

  return `用户 #${scopedUserID.value}`
})

watch(
  () => [route.query.tab, route.query.user_id],
  () => {
    const nextTab = normalizeAdminUsersTab(route.query.tab)
    const tabChanged = activeTab.value !== nextTab

    activeTab.value = nextTab
    scopedUserID.value = parseRoutePositiveInt(route.query.user_id)
    scopedUsername.value = ''
    currentPage.value = 1

    if (!tabChanged) {
      loadCurrentTab()
    }
  },
  { immediate: true }
)

watch(activeTab, (tab) => {
  currentPage.value = 1
  if (normalizeAdminUsersTab(route.query.tab) !== tab) {
    router.replace({ path: route.path, query: buildUsersRouteQuery({ tab }) })
    return
  }

  loadCurrentTab()
})

function normalizeRouteString(value) {
  return typeof value === 'string' ? value.trim() : ''
}

function parseRoutePositiveInt(value) {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0
}

function normalizeAdminUsersTab(value) {
  const tab = normalizeRouteString(value)
  return ['users', 'verification'].includes(tab) ? tab : 'users'
}

function buildUsersRouteQuery({
  tab = activeTab.value,
  userID = scopedUserID.value
} = {}) {
  const query = {}
  if (tab && tab !== 'users') {
    query.tab = tab
  }
  if (Number(userID) > 0) {
    query.user_id = String(userID)
  }

  return query
}

function loadCurrentTab() {
  if (activeTab.value === 'verification') {
    loadVerificationRecords()
    return
  }

  loadUsers()
}

async function loadUsers() {
  loading.value = true
  try {
    const res = await adminAPI.getUsers({
      page: currentPage.value,
      page_size: pageSize.value,
      user_id: scopedUserID.value || undefined
    })
    users.value = res.list || []
    total.value = res.total || 0
    scopedUsername.value = users.value[0]?.username || scopedUsername.value
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadVerificationRecords() {
  loadingVerification.value = true
  try {
    const res = await adminAPI.getEmailVerifications({
      page: currentPage.value,
      page_size: pageSize.value,
      audit_state: verificationAuditState.value,
      user_id: scopedUserID.value || undefined
    })
    verificationRecords.value = res.list || []
    verificationTotal.value = res.total || 0
    scopedUsername.value = verificationRecords.value[0]?.username || scopedUsername.value
  } catch (e) {
    ElMessage.error('加载验证记录失败')
  } finally {
    loadingVerification.value = false
  }
}

async function cleanupVerificationRecords() {
  cleaningVerificationRecords.value = true
  try {
    const res = await adminAPI.cleanupEmailVerifications()
    ElMessage.success(`邮箱验证记录清理完成，本次删除 ${res.deleted_count || 0} 条`)
    currentPage.value = 1
    await loadVerificationRecords()
  } catch (e) {
    ElMessage.error(e.error || '清理邮箱验证记录失败')
  } finally {
    cleaningVerificationRecords.value = false
  }
}

async function showDebugVerifyURL(res) {
  if (!res?.verify_url) {
    return
  }

  await ElMessageBox.alert(res.verify_url, '开发模式验证链接', {
    confirmButtonText: '关闭'
  })
}

function handleVerificationFilterChange() {
  currentPage.value = 1
  loadVerificationRecords()
}

function openUserVerificationHistory(user) {
  const targetUserID = user?.id || scopedUserID.value
  if (!targetUserID) {
    return
  }

  router.push({
    path: '/admin/users',
    query: buildUsersRouteQuery({
      tab: 'verification',
      userID: targetUserID
    })
  })
}

function openUserListScope() {
  if (!scopedUserID.value) {
    return
  }

  router.push({
    path: '/admin/users',
    query: buildUsersRouteQuery({
      tab: 'users',
      userID: scopedUserID.value
    })
  })
}

function clearUserScope() {
  scopedUsername.value = ''
  router.replace({ path: route.path, query: buildUsersRouteQuery({ userID: 0 }) })
}

async function resendVerification(row) {
  try {
    const res = await adminAPI.resendEmailVerification({
      user_id: row.user_id
    })
    ElMessage.success(res.message || '验证邮件已发送')
    await showDebugVerifyURL(res)
    await loadVerificationRecords()
  } catch (e) {
    ElMessage.error(e.error || '发送验证邮件失败')
  }
}

async function invalidatePendingEmailChange(row) {
  try {
    await ElMessageBox.confirm('作废后，当前待验证邮箱变更将被取消，用户继续保留原邮箱。是否继续？', '作废邮箱变更', {
      type: 'warning',
      confirmButtonText: '继续作废',
      cancelButtonText: '取消'
    })

    const res = await adminAPI.invalidatePendingEmailChange({
      user_id: row.user_id
    })
    ElMessage.success(res.message || '待验证邮箱变更已作废')
    await loadVerificationRecords()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(e.error || '作废邮箱变更失败')
    }
  }
}

async function deleteUser(id) {
  try {
    await ElMessageBox.confirm('确定要删除这个用户吗？', '提示', { type: 'warning' })
    await adminAPI.deleteUser(id)
    ElMessage.success('删除成功')
    loadUsers()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

function formatDate(date) {
  if (!date) return ''
  return new Date(date).toLocaleDateString('zh-CN')
}

function formatDateTime(date) {
  if (!date) return ''
  return new Date(date).toLocaleString('zh-CN')
}

function getAuditStateLabel(auditState) {
  switch (auditState) {
    case 'used':
      return '已使用'
    case 'expired':
      return '已过期'
    default:
      return '待使用'
  }
}

function getAuditStateTagType(auditState) {
  switch (auditState) {
    case 'used':
      return 'success'
    case 'expired':
      return 'info'
    default:
      return 'warning'
  }
}

function getCurrentUserStateLabel(state) {
  switch (state) {
    case 'verified':
      return '当前已验证'
    case 'pending':
      return '当前待验证'
    case 'unverified':
      return '当前未验证'
    case 'superseded':
      return '已被新目标替代'
    case 'deleted':
      return '用户已删'
    default:
      return '当前已失效'
  }
}

function getCurrentUserStateTagType(state) {
  switch (state) {
    case 'verified':
      return 'success'
    case 'pending':
      return 'warning'
    case 'unverified':
      return 'danger'
    case 'superseded':
      return 'primary'
    default:
      return 'info'
  }
}

function canLocateUser(row) {
  return Number(row?.user_id) > 0 && row?.current_user_state !== 'deleted'
}

function canResendVerification(row) {
  return Number(row?.user_id) > 0 && ['pending', 'unverified'].includes(row?.current_user_state)
}

function canInvalidatePendingEmailChange(row) {
  return Number(row?.user_id) > 0 && row?.current_user_state === 'pending'
}

function goToUserContext(row) {
  router.push({
    path: '/admin/users',
    query: buildUsersRouteQuery({
      tab: 'users',
      userID: row?.user_id || 0
    })
  })
}

function getUserRowClassName({ row }) {
  return scopedUserID.value > 0 && row?.id === scopedUserID.value ? 'is-focused-row' : ''
}
</script>

<style scoped>
.users-page {
  padding: 20px;
}

.scope-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  margin-bottom: 16px;
  background: #f4f8ff;
  border: 1px solid #d9e7ff;
  border-radius: 10px;
}

.scope-text {
  color: #2b4c7e;
  font-size: 14px;
}

.scope-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.filter-select {
  width: 180px;
}

.toolbar-tip {
  color: #909399;
  font-size: 13px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.is-focused-row) {
  --el-table-tr-bg-color: #fff7db;
}
</style>
