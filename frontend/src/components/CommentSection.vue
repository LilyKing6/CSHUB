<template>
  <section v-if="enabled" class="comments-section">
    <h3 class="section-title">评论 ({{ comments.length }})</h3>

    <div v-if="canComment" class="comment-form">
      <p v-if="guestCommentHint" class="guest-comment-hint">{{ guestCommentHint }}</p>
      <GuestCommentFields
        :show-name="showGuestNameInput"
        :show-email="guestEmailVerificationEnabled"
        :show-captcha="guestCaptchaEnabled"
        :name="guestName"
        :email="guestEmail"
        :captcha-question="guestCaptchaQuestion"
        :captcha-answer="guestCaptchaAnswer"
        :captcha-loading="guestCaptchaLoading"
        @update:name="guestName = $event"
        @update:email="guestEmail = $event"
        @update:captcha-answer="guestCaptchaAnswer = $event"
        @refresh-captcha="refreshGuestCaptcha"
      />
      <el-input
        v-model="newComment"
        type="textarea"
        :rows="3"
        placeholder="写下你的评论..."
      />
      <el-button type="primary" @click="submitComment" :loading="submitting">提交评论</el-button>
    </div>
    <div v-else class="login-tip">
      <el-button type="primary" @click="goToLogin">登录</el-button> 后发表评论
    </div>

    <div class="comments-list">
      <div v-for="comment in comments" :key="comment.id" class="comment-item">
        <div class="comment-header">
          <el-avatar :size="36" :src="comment.user?.avatar">
            {{ getCommentAuthorInitial(comment) }}
          </el-avatar>
          <div class="comment-info">
            <span class="comment-author">{{ getCommentAuthorName(comment) }}</span>
            <span class="comment-date">{{ formatDate(comment.created_at) }}</span>
          </div>
        </div>
        <div class="comment-content">{{ comment.content }}</div>
        <div v-if="canComment" class="comment-actions">
          <el-button type="primary" link @click="toggleReply(comment.id)">
            {{ activeReplyId === comment.id ? '取消回复' : '回复' }}
          </el-button>
        </div>
        <div v-if="activeReplyId === comment.id && canComment" class="reply-editor">
          <GuestCommentFields
            :show-name="showGuestNameInput"
            :show-email="guestEmailVerificationEnabled"
            :show-captcha="guestCaptchaEnabled"
            :name="guestName"
            :email="guestEmail"
            :captcha-question="guestCaptchaQuestion"
            :captcha-answer="guestCaptchaAnswer"
            :captcha-loading="guestCaptchaLoading"
            @update:name="guestName = $event"
            @update:email="guestEmail = $event"
            @update:captcha-answer="guestCaptchaAnswer = $event"
            @refresh-captcha="refreshGuestCaptcha"
          />
          <el-input
            v-model="replyContent"
            type="textarea"
            :rows="2"
            placeholder="回复这条评论..."
          />
          <el-button type="primary" @click="submitReply(comment)" :loading="replySubmitting">提交回复</el-button>
        </div>
        <div v-if="comment.replies?.length" class="comment-replies">
          <div v-for="reply in comment.replies" :key="reply.id" class="reply-item">
            <div class="comment-header">
              <el-avatar :size="28" :src="reply.user?.avatar">
                {{ getCommentAuthorInitial(reply) }}
              </el-avatar>
              <div class="comment-info">
                <span class="comment-author">{{ getCommentAuthorName(reply) }}</span>
                <span class="comment-date">{{ formatDate(reply.created_at) }}</span>
              </div>
            </div>
            <div class="comment-content">{{ reply.content }}</div>
          </div>
        </div>
      </div>
      <el-empty v-if="!comments.length" description="暂无评论" />
    </div>
  </section>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { commentAPI } from '@/api'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import { formatDate } from '@/utils/format'
import { useGuestCommentFields } from '@/composables/useGuestCommentFields'
import GuestCommentFields from '@/components/GuestCommentFields.vue'

const GUEST_COMMENT_TYPE = 'comment'

const props = defineProps({
  articleId: { type: Number, required: true },
  articleSlug: { type: String, required: true },
  enabled: { type: Boolean, default: true },
  canComment: { type: Boolean, default: true }
})

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const {
  guestName, guestEmail, guestCaptchaQuestion, guestCaptchaAnswer, guestCaptchaLoading,
  guestCaptchaEnabled, showGuestNameInput, guestEmailVerificationEnabled, guestCommentHint,
  refreshGuestCaptcha, loadGuestCaptcha, withGuestCommentPayload,
  getCommentSuccessMessage, maybeRedirectToGuestCommentVerification
} = useGuestCommentFields()

const comments = ref([])
const newComment = ref('')
const submitting = ref(false)
const activeReplyId = ref(null)
const replyContent = ref('')
const replySubmitting = ref(false)

const getCommentAuthorName = (comment) => (
  comment?.user?.nickname || comment?.user?.username || comment?.guest_name || '游客'
)

const getCommentAuthorInitial = (comment) => {
  const name = getCommentAuthorName(comment).trim()
  return name ? name[0] : '游'
}

const goToLogin = () => {
  router.push({ path: '/login', query: { redirect: route.fullPath } })
}

const loadComments = async () => {
  if (!props.enabled) {
    comments.value = []
    return
  }
  try {
    const res = await commentAPI.getByArticle(props.articleSlug)
    comments.value = res || []
  } catch (e) {
    console.error('Failed to load comments:', e)
  }
}

const submitComment = async () => {
  if (!props.canComment) {
    goToLogin()
    return
  }
  if (!newComment.value.trim()) {
    ElMessage.warning('请输入评论内容')
    return
  }

  const payload = await withGuestCommentPayload({
    article_id: props.articleId,
    content: newComment.value
  })
  if (!payload) return

  submitting.value = true
  try {
    const res = await commentAPI.create(payload)
    ElMessage.success(getCommentSuccessMessage(res, '评论成功'))
    newComment.value = ''
    if (maybeRedirectToGuestCommentVerification(res, GUEST_COMMENT_TYPE)) return
    await loadGuestCaptcha(true)
    await loadComments()
  } catch (e) {
    if (guestCaptchaEnabled.value) await loadGuestCaptcha(true)
    ElMessage.error(e.error || '评论失败')
  } finally {
    submitting.value = false
  }
}

const toggleReply = (commentID) => {
  if (!props.canComment) {
    goToLogin()
    return
  }
  if (activeReplyId.value === commentID) {
    activeReplyId.value = null
    replyContent.value = ''
    return
  }
  activeReplyId.value = commentID
  replyContent.value = ''
}

const submitReply = async (comment) => {
  if (!props.canComment) {
    goToLogin()
    return
  }
  if (!replyContent.value.trim()) {
    ElMessage.warning('请输入回复内容')
    return
  }

  const payload = await withGuestCommentPayload({
    article_id: props.articleId,
    parent_id: comment.id,
    content: replyContent.value
  })
  if (!payload) return

  replySubmitting.value = true
  try {
    const res = await commentAPI.create(payload)
    ElMessage.success(getCommentSuccessMessage(res, '回复成功'))
    activeReplyId.value = null
    replyContent.value = ''
    if (maybeRedirectToGuestCommentVerification(res, GUEST_COMMENT_TYPE)) return
    await loadGuestCaptcha(true)
    await loadComments()
  } catch (e) {
    if (guestCaptchaEnabled.value) await loadGuestCaptcha(true)
    ElMessage.error(e.error || '回复失败')
  } finally {
    replySubmitting.value = false
  }
}

onMounted(() => {
  loadGuestCaptcha()
  loadComments()
})

watch(() => props.articleSlug, () => {
  activeReplyId.value = null
  replyContent.value = ''
  loadGuestCaptcha()
  loadComments()
})

defineExpose({ loadComments })
</script>

<style scoped>
.comments-section {
  margin-top: 48px;
  padding-top: 32px;
  border-top: 1px solid #eee;
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 20px;
}

.comment-form {
  margin-bottom: 24px;
}

.guest-comment-hint {
  margin-bottom: 12px;
  color: #999;
  font-size: 13px;
}

.comment-form .el-button {
  margin-top: 12px;
}

.login-tip {
  margin-bottom: 24px;
  color: #666;
}

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.comment-item {
  padding: 16px;
  background: #f9f9f9;
  border-radius: 8px;
}

.comment-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.comment-info {
  display: flex;
  flex-direction: column;
}

.comment-author {
  font-weight: 500;
  font-size: 14px;
}

.comment-date {
  font-size: 12px;
  color: #999;
}

.comment-content {
  font-size: 14px;
  line-height: 1.6;
  color: #333;
}

.comment-actions {
  margin-top: 8px;
}

.reply-editor {
  margin-top: 12px;
}

.reply-editor .el-button {
  margin-top: 10px;
}

.comment-replies {
  margin-top: 16px;
  padding-left: 48px;
}

.reply-item {
  padding: 12px;
  background: #fff;
  border-radius: 6px;
  margin-top: 8px;
}
</style>
