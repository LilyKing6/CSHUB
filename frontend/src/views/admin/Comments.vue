<template>
  <div class="comments-page">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="文章评论" name="comments">
        <ModerationScopeBanner
          :show="hasModerationScope"
          :scope-text="moderationScopeText"
          :show-expand-to-article="!!scopedArticleSlug && !!scopedCommentID"
          @clear="clearModerationScope"
          @expand="expandToArticleScope"
        />
        <div class="toolbar">
          <el-select v-model="authorFilter" class="filter-select" @change="handleAuthorFilterChange">
            <el-option
              v-for="option in authorFilterOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <span class="toolbar-tip">用于快速定位待验证游客评论</span>
        </div>
        <el-table :data="comments" v-loading="loading" style="width: 100%" :row-class-name="getCommentRowClassName">
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="article.title" label="文章" min-width="150" show-overflow-tooltip />
          <el-table-column label="用户" width="120">
            <template #default="{ row }">
              {{ getCommentAuthor(row) }}
            </template>
          </el-table-column>
          <el-table-column label="邮箱验证" width="90">
            <template #default="{ row }">
              <span>{{ getGuestEmailVerificationLabel(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="content" label="内容" min-width="200" show-overflow-tooltip />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="getReviewTagType(row)">{{ getReviewLabel(row) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="review_reason" label="审核原因" min-width="160" show-overflow-tooltip />
          <el-table-column prop="created_at" label="发布时间" width="120">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="300" fixed="right">
            <template #default="{ row }">
              <el-button v-if="hasPendingGuestEmailVerification(row)" type="primary" link @click="resendGuestVerification(row, guestCommentTypeComment)">重发验证</el-button>
              <el-button v-if="hasPendingGuestEmailVerification(row)" type="warning" link @click="invalidateGuestVerification(row, guestCommentTypeComment)">作废验证</el-button>
              <el-button v-if="isPending(row)" type="success" link @click="approveComment(row)">通过</el-button>
              <el-button v-if="isPending(row)" type="warning" link @click="rejectComment(row)">驳回</el-button>
              <el-button v-else-if="isApproved(row)" type="primary" link @click="hideComment(row)">隐藏</el-button>
              <el-button v-else type="success" link @click="approveComment(row)">启用</el-button>
              <el-button type="danger" link @click="deleteComment(row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="划线评论" name="highlight">
        <ModerationScopeBanner
          :show="hasModerationScope"
          :scope-text="moderationScopeText"
          :show-expand-to-article="!!scopedArticleSlug && !!scopedCommentID"
          @clear="clearModerationScope"
          @expand="expandToArticleScope"
        />
        <div class="toolbar">
          <el-select v-model="authorFilter" class="filter-select" @change="handleAuthorFilterChange">
            <el-option
              v-for="option in authorFilterOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <span class="toolbar-tip">用于快速定位待验证游客评论</span>
        </div>
        <el-table :data="highlightComments" v-loading="loadingHighlight" style="width: 100%" :row-class-name="getHighlightRowClassName">
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="article.title" label="文章" min-width="150" show-overflow-tooltip />
          <el-table-column prop="selected_text" label="选中内容" min-width="150" show-overflow-tooltip />
          <el-table-column label="用户" width="120">
            <template #default="{ row }">
              {{ getCommentAuthor(row) }}
            </template>
          </el-table-column>
          <el-table-column label="邮箱验证" width="90">
            <template #default="{ row }">
              <span>{{ getGuestEmailVerificationLabel(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="content" label="评论内容" min-width="200" show-overflow-tooltip />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="getReviewTagType(row)">{{ getReviewLabel(row) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="review_reason" label="审核原因" min-width="160" show-overflow-tooltip />
          <el-table-column prop="created_at" label="发布时间" width="120">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="300" fixed="right">
            <template #default="{ row }">
              <el-button v-if="hasPendingGuestEmailVerification(row)" type="primary" link @click="resendGuestVerification(row, guestCommentTypeHighlight)">重发验证</el-button>
              <el-button v-if="hasPendingGuestEmailVerification(row)" type="warning" link @click="invalidateGuestVerification(row, guestCommentTypeHighlight)">作废验证</el-button>
              <el-button v-if="isPending(row)" type="success" link @click="approveHighlightComment(row)">通过</el-button>
              <el-button v-if="isPending(row)" type="warning" link @click="rejectHighlightComment(row)">驳回</el-button>
              <el-button v-else-if="isApproved(row)" type="primary" link @click="hideHighlightComment(row)">隐藏</el-button>
              <el-button v-else type="success" link @click="approveHighlightComment(row)">启用</el-button>
              <el-button type="danger" link @click="deleteHighlightComment(row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="验证记录" name="verification">
        <div class="toolbar">
          <el-select v-model="verificationCommentType" class="filter-select" @change="handleVerificationFilterChange">
            <el-option
              v-for="option in verificationCommentTypeOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <el-select v-model="verificationAuditState" class="filter-select" @change="handleVerificationFilterChange">
            <el-option
              v-for="option in verificationAuditStateOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          <el-button :loading="cleaningVerificationRecords" @click="cleanupVerificationRecords">立即清理旧记录</el-button>
          <span class="toolbar-tip">按评论类型和记录状态审计游客邮箱验证历史</span>
        </div>
        <el-table :data="verificationRecords" v-loading="loadingVerification" style="width: 100%">
          <el-table-column prop="id" label="记录ID" width="80" />
          <el-table-column label="类型" width="90">
            <template #default="{ row }">
              {{ getCommentTypeLabel(row.comment_type) }}
            </template>
          </el-table-column>
          <el-table-column prop="article_title" label="文章" min-width="150" show-overflow-tooltip />
          <el-table-column label="游客" width="110">
            <template #default="{ row }">
              {{ row.guest_name || '游客' }}
            </template>
          </el-table-column>
          <el-table-column prop="email_masked" label="邮箱" min-width="180" show-overflow-tooltip />
          <el-table-column label="记录状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getAuditStateTagType(row.audit_state)">{{ getAuditStateLabel(row.audit_state) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="当前评论状态" width="110">
            <template #default="{ row }">
              <el-tag :type="getCurrentTargetStateTagType(row.current_target_state)">
                {{ getCurrentTargetStateLabel(row.current_target_state) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="context_text" label="关联片段" min-width="160" show-overflow-tooltip />
          <el-table-column prop="comment_preview" label="评论内容" min-width="200" show-overflow-tooltip />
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
          <el-table-column label="定位" width="100" fixed="right">
            <template #default="{ row }">
              <el-button
                v-if="canLocateAuditRecord(row)"
                type="primary"
                link
                @click="goToModerationContext(row)"
              >
                定位评论
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <div class="pagination" v-if="activeTab === 'comments' && total > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="loadComments"
      />
    </div>
    <div class="pagination" v-else-if="activeTab === 'highlight' && highlightTotal > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="highlightTotal"
        layout="total, prev, pager, next"
        @current-change="loadHighlightComments"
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
import { formatDate, formatDateTime } from '@/utils/format'
import { getReviewState, isPending, isApproved, getReviewLabel, getReviewTagType } from '@/composables/useReviewState'
import ModerationScopeBanner from '@/components/ModerationScopeBanner.vue'

const route = useRoute()
const router = useRouter()
const activeTab = ref('comments')
const loading = ref(false)
const loadingHighlight = ref(false)
const loadingVerification = ref(false)
const cleaningVerificationRecords = ref(false)
const comments = ref([])
const highlightComments = ref([])
const verificationRecords = ref([])
const authorFilter = ref('all')
const verificationCommentType = ref('')
const verificationAuditState = ref('')
const currentPage = ref(1)
const pageSize = ref(15)
const total = ref(0)
const highlightTotal = ref(0)
const verificationTotal = ref(0)
const authorFilterOptions = [
  { label: '全部评论', value: 'all' },
  { label: '注册用户', value: 'registered' },
  { label: '游客全部', value: 'guest_all' },
  { label: '游客待验证', value: 'guest_pending' },
  { label: '游客已验证', value: 'guest_verified' }
]
const guestCommentTypeComment = 'comment'
const guestCommentTypeHighlight = 'highlight_comment'
const verificationCommentTypeOptions = [
  { label: '全部类型', value: '' },
  { label: '文章评论', value: guestCommentTypeComment },
  { label: '划线评论', value: guestCommentTypeHighlight }
]
const verificationAuditStateOptions = [
  { label: '全部记录', value: '' },
  { label: '待使用', value: 'pending' },
  { label: '已使用', value: 'used' },
  { label: '已过期', value: 'expired' }
]
const scopedArticleSlug = ref('')
const scopedCommentID = ref(0)
const scopedArticleTitle = ref('')
const hasModerationScope = computed(() => (
  activeTab.value !== 'verification' &&
  (!!scopedArticleSlug.value || scopedCommentID.value > 0)
))
const moderationScopeText = computed(() => {
  const articleLabel = scopedArticleTitle.value || scopedArticleSlug.value || '指定文章'
  if (scopedCommentID.value > 0) {
    return `${articleLabel} / 评论 #${scopedCommentID.value}`
  }

  return `${articleLabel} / 全部评论`
})

watch(
  () => [route.query.tab, route.query.article_slug, route.query.comment_id],
  () => {
    const nextTab = normalizeAdminCommentsTab(route.query.tab)
    const tabChanged = activeTab.value !== nextTab

    activeTab.value = nextTab
    scopedArticleSlug.value = normalizeRouteString(route.query.article_slug)
    scopedCommentID.value = parseRoutePositiveInt(route.query.comment_id)
    scopedArticleTitle.value = ''
    currentPage.value = 1

    if (!tabChanged) {
      loadCurrentTab()
    }
  },
  { immediate: true }
)

watch(activeTab, (tab) => {
  currentPage.value = 1
  if (normalizeAdminCommentsTab(route.query.tab) !== tab) {
    router.replace({ path: route.path, query: buildCommentsRouteQuery({ tab }) })
    return
  }

  loadCurrentTab()
})

function loadCurrentTab() {
  if (activeTab.value === 'comments') {
    loadComments()
    return
  }

  if (activeTab.value === 'highlight') {
    loadHighlightComments()
    return
  }

  loadVerificationRecords()
}

async function loadComments() {
  loading.value = true
  try {
    const res = await adminAPI.getComments({
      page: currentPage.value,
      page_size: pageSize.value,
      author_filter: scopedCommentID.value > 0 ? 'all' : authorFilter.value,
      article_slug: scopedArticleSlug.value,
      comment_id: scopedCommentID.value || undefined
    })
    comments.value = res.list || []
    total.value = res.total || 0
    scopedArticleTitle.value = comments.value[0]?.article?.title || scopedArticleTitle.value
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadHighlightComments() {
  loadingHighlight.value = true
  try {
    const res = await adminAPI.getHighlightComments({
      page: currentPage.value,
      page_size: pageSize.value,
      author_filter: scopedCommentID.value > 0 ? 'all' : authorFilter.value,
      article_slug: scopedArticleSlug.value,
      comment_id: scopedCommentID.value || undefined
    })
    highlightComments.value = res.list || []
    highlightTotal.value = res.total || 0
    scopedArticleTitle.value = highlightComments.value[0]?.article?.title || scopedArticleTitle.value
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loadingHighlight.value = false
  }
}

async function loadVerificationRecords() {
  loadingVerification.value = true
  try {
    const res = await adminAPI.getGuestCommentEmailVerifications({
      page: currentPage.value,
      page_size: pageSize.value,
      comment_type: verificationCommentType.value,
      audit_state: verificationAuditState.value
    })
    verificationRecords.value = res.list || []
    verificationTotal.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载验证记录失败')
  } finally {
    loadingVerification.value = false
  }
}

const cleanupVerificationRecords = async () => {
  cleaningVerificationRecords.value = true
  try {
    const res = await adminAPI.cleanupGuestCommentEmailVerifications()
    ElMessage.success(`验证记录清理完成，本次删除 ${res.deleted_count || 0} 条`)
    currentPage.value = 1
    await loadVerificationRecords()
  } catch (e) {
    ElMessage.error(e.error || '清理验证记录失败')
  } finally {
    cleaningVerificationRecords.value = false
  }
}

const handleAuthorFilterChange = () => {
  currentPage.value = 1
  if (activeTab.value === 'comments') {
    loadComments()
    return
  }

  loadHighlightComments()
}

const handleVerificationFilterChange = () => {
  currentPage.value = 1
  loadVerificationRecords()
}

function normalizeRouteString(value) {
  return typeof value === 'string' ? value.trim() : ''
}

function parseRoutePositiveInt(value) {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0
}

function normalizeAdminCommentsTab(value) {
  const tab = normalizeRouteString(value)
  return ['comments', 'highlight', 'verification'].includes(tab) ? tab : 'comments'
}

function buildCommentsRouteQuery({
  tab = activeTab.value,
  articleSlug = scopedArticleSlug.value,
  commentID = scopedCommentID.value
} = {}) {
  const query = {}
  if (tab && tab !== 'comments') {
    query.tab = tab
  }
  if (articleSlug) {
    query.article_slug = articleSlug
  }
  if (Number(commentID) > 0) {
    query.comment_id = String(commentID)
  }

  return query
}

const clearModerationScope = () => {
  scopedArticleTitle.value = ''
  router.replace({ path: route.path, query: buildCommentsRouteQuery({ commentID: 0, articleSlug: '' }) })
}

const expandToArticleScope = () => {
  if (!scopedArticleSlug.value) {
    return
  }

  router.replace({ path: route.path, query: buildCommentsRouteQuery({ articleSlug: scopedArticleSlug.value, commentID: 0 }) })
}

const approveComment = async (row) => {
  try {
    await adminAPI.updateComment(row.id, {
      status: 1,
      review_state: 'approved',
      review_reason: ''
    })
    ElMessage.success('更新成功')
    loadComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const rejectComment = async (row) => {
  try {
    await adminAPI.updateComment(row.id, {
      status: 0,
      review_state: 'rejected',
      review_reason: row.review_reason || '审核未通过'
    })
    ElMessage.success('更新成功')
    loadComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const hideComment = async (row) => {
  try {
    await adminAPI.updateComment(row.id, {
      status: 0,
      review_state: 'hidden',
      review_reason: ''
    })
    ElMessage.success('更新成功')
    loadComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const approveHighlightComment = async (row) => {
  try {
    await adminAPI.updateHighlightComment(row.id, {
      status: 1,
      review_state: 'approved',
      review_reason: ''
    })
    ElMessage.success('更新成功')
    loadHighlightComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const rejectHighlightComment = async (row) => {
  try {
    await adminAPI.updateHighlightComment(row.id, {
      status: 0,
      review_state: 'rejected',
      review_reason: row.review_reason || '审核未通过'
    })
    ElMessage.success('更新成功')
    loadHighlightComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const hideHighlightComment = async (row) => {
  try {
    await adminAPI.updateHighlightComment(row.id, {
      status: 0,
      review_state: 'hidden',
      review_reason: ''
    })
    ElMessage.success('更新成功')
    loadHighlightComments()
  } catch (e) {
    ElMessage.error('更新失败')
  }
}

const deleteComment = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这条评论吗？', '提示', { type: 'warning' })
    await adminAPI.deleteComment(id)
    ElMessage.success('删除成功')
    loadComments()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const deleteHighlightComment = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这条评论吗？', '提示', { type: 'warning' })
    await adminAPI.deleteHighlightComment(id)
    ElMessage.success('删除成功')
    loadHighlightComments()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const showDebugVerifyURL = async (res) => {
  if (!res?.verify_url) {
    return
  }

  await ElMessageBox.alert(res.verify_url, '开发模式验证链接', {
    confirmButtonText: '关闭'
  })
}

const resendGuestVerification = async (row, commentType) => {
  try {
    const res = await adminAPI.resendGuestCommentVerification({
      comment_type: commentType,
      comment_id: row.id
    })
    ElMessage.success(res.message || '验证邮件已发送')
    await showDebugVerifyURL(res)
  } catch (e) {
    ElMessage.error(e.error || '发送验证邮件失败')
  }
}

const invalidateGuestVerification = async (row, commentType) => {
  try {
    await ElMessageBox.confirm('作废后，该评论将不再等待邮箱验证；若当前可见，会同时转为隐藏。是否继续？', '作废验证', {
      type: 'warning',
      confirmButtonText: '继续作废',
      cancelButtonText: '取消'
    })

    const res = await adminAPI.invalidateGuestCommentVerification({
      comment_type: commentType,
      comment_id: row.id
    })
    ElMessage.success(res.message || '待验证状态已作废')

    if (activeTab.value === 'comments') {
      await loadComments()
      return
    }

    await loadHighlightComments()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(e.error || '作废验证失败')
    }
  }
}

const getCommentAuthor = (comment) => {
  return comment?.user?.nickname || comment?.user?.username || comment?.guest_name || '游客'
}

const getGuestEmailVerificationLabel = (comment) => {
  if (comment?.user_id) {
    return '-'
  }

  if (!comment?.guest_email_required) {
    return '无需验证'
  }

  return comment?.guest_email_verified ? '已验证' : '待验证'
}

const hasPendingGuestEmailVerification = (comment) => {
  return !comment?.user_id && comment?.guest_email_required && !comment?.guest_email_verified
}

const getCommentTypeLabel = (commentType) => {
  return commentType === guestCommentTypeHighlight ? '划线评论' : '文章评论'
}

const getAuditStateLabel = (auditState) => {
  switch (auditState) {
    case 'used':
      return '已使用'
    case 'expired':
      return '已过期'
    default:
      return '待使用'
  }
}

const getAuditStateTagType = (auditState) => {
  switch (auditState) {
    case 'used':
      return 'success'
    case 'expired':
      return 'info'
    default:
      return 'warning'
  }
}

const getCurrentTargetStateLabel = (state) => {
  switch (state) {
    case 'verified':
      return '当前已验证'
    case 'invalidated':
      return '已作废'
    case 'deleted':
      return '评论已删'
    default:
      return '当前待验证'
  }
}

const getCurrentTargetStateTagType = (state) => {
  switch (state) {
    case 'verified':
      return 'success'
    case 'invalidated':
      return 'warning'
    case 'deleted':
      return 'info'
    default:
      return 'danger'
  }
}

const canLocateAuditRecord = (row) => {
  return !!row?.article_slug && Number(row?.comment_id) > 0 && row?.current_target_state !== 'deleted'
}

const goToModerationContext = (row) => {
  const tab = row?.comment_type === guestCommentTypeHighlight ? 'highlight' : 'comments'
  router.push({
    path: '/admin/comments',
    query: buildCommentsRouteQuery({
      tab,
      articleSlug: row?.article_slug || '',
      commentID: row?.comment_id || 0
    })
  })
}

const getCommentRowClassName = ({ row }) => (
  scopedCommentID.value > 0 && row?.id === scopedCommentID.value ? 'is-focused-row' : ''
)

const getHighlightRowClassName = ({ row }) => (
  scopedCommentID.value > 0 && row?.id === scopedCommentID.value ? 'is-focused-row' : ''
)
</script>

<style scoped>
.comments-page {
  padding: 20px;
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
