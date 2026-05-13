<template>
  <div class="verification-page">
    <div class="card">
      <h1 class="title">验证游客评论邮箱</h1>
      <p class="desc">{{ statusText }}</p>
      <div class="actions">
        <el-button
          type="primary"
          :loading="loading"
          @click="handlePrimaryAction"
          class="submit-btn"
        >
          {{ actionText }}
        </el-button>
        <el-button
          v-if="canResend"
          :loading="resending"
          @click="handleResend"
          class="submit-btn"
        >
          重新发送验证邮件
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { guestCommentEmailVerificationAPI } from '@/api'
import { ElMessage } from 'element-plus'
import { getEmailVerificationToken } from '@/utils/emailVerification'
import {
  findPendingGuestCommentVerification,
  removePendingGuestCommentVerification,
  savePendingGuestCommentVerification
} from '@/utils/guestCommentVerification'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const resending = ref(false)
const verified = ref(false)
const articleSlug = ref('')
const errorText = ref('')
const pendingVerification = ref(null)

const routeToken = computed(() => (
  typeof route.query.token === 'string' ? route.query.token.trim() : ''
))
const routeCommentType = computed(() => (
  typeof route.query.comment_type === 'string' ? route.query.comment_type.trim() : ''
))
const routeCommentID = computed(() => {
  const value = Number(route.query.comment_id)
  return Number.isInteger(value) && value > 0 ? value : 0
})

const syncPendingVerification = () => {
  pendingVerification.value = findPendingGuestCommentVerification({
    commentType: routeCommentType.value,
    commentID: routeCommentID.value,
    token: routeToken.value
  })
}

watch(
  () => [route.query.token, route.query.comment_type, route.query.comment_id],
  () => {
    syncPendingVerification()
    errorText.value = ''
  },
  { immediate: true }
)

const canResend = computed(() => !verified.value && (
  !!routeToken.value ||
  !!pendingVerification.value?.email
))

const statusText = computed(() => {
  if (verified.value) {
    return articleSlug.value ? '邮箱验证成功，评论已激活。' : '邮箱验证成功。'
  }

  if (errorText.value) {
    return errorText.value
  }

  if (routeToken.value) {
    return '点击下方按钮完成游客评论邮箱验证。'
  }

  if (pendingVerification.value?.email) {
    return `验证邮件已发送至 ${pendingVerification.value.email}，请点击邮件中的链接完成验证。若暂未收到，可重新发送。`
  }

  return '缺少有效的验证信息，可尝试重新发送验证邮件或返回文章页。'
})

const actionText = computed(() => {
  if (!verified.value) {
    return routeToken.value ? '立即验证' : (articleSlug.value || pendingVerification.value?.article_slug ? '返回文章' : '返回首页')
  }

  return articleSlug.value ? '返回文章' : '返回首页'
})

const persistPendingVerification = (res) => {
  if (!res?.comment_type || !res?.comment_id) {
    return null
  }

  const next = savePendingGuestCommentVerification({
    comment_type: res.comment_type,
    comment_id: res.comment_id,
    email: res.email || pendingVerification.value?.email || '',
    article_slug: res.article_slug || pendingVerification.value?.article_slug || '',
    token: getEmailVerificationToken(res.verify_url)
  })
  pendingVerification.value = next
  return next
}

const goBack = () => {
  const slug = articleSlug.value || pendingVerification.value?.article_slug
  if (slug) {
    router.push(`/article/${slug}`)
    return
  }

  router.push('/')
}

const handlePrimaryAction = async () => {
  if (verified.value || !routeToken.value) {
    goBack()
    return
  }

  loading.value = true
  try {
    const res = await guestCommentEmailVerificationAPI.confirm({ token: routeToken.value })
    articleSlug.value = res?.article_slug || pendingVerification.value?.article_slug || ''
    verified.value = true
    errorText.value = ''

    const commentType = res?.comment_type || routeCommentType.value || pendingVerification.value?.comment_type
    const commentID = Number(res?.comment_id || routeCommentID.value || pendingVerification.value?.comment_id)
    if (commentType && commentID > 0) {
      removePendingGuestCommentVerification({ commentType, commentID })
      syncPendingVerification()
    }

    ElMessage.success('邮箱验证成功')
  } catch (e) {
    errorText.value = e.error || '邮箱验证失败'
    ElMessage.error(errorText.value)
  } finally {
    loading.value = false
  }
}

const handleResend = async () => {
  const payload = routeToken.value
    ? { token: routeToken.value }
    : pendingVerification.value
      ? {
          comment_type: pendingVerification.value.comment_type,
          comment_id: pendingVerification.value.comment_id,
          email: pendingVerification.value.email
        }
      : null

  if (!payload) {
    ElMessage.error('缺少待验证评论信息')
    return
  }

  resending.value = true
  try {
    const res = await guestCommentEmailVerificationAPI.resend(payload)
    const next = persistPendingVerification(res)

    articleSlug.value = res?.article_slug || next?.article_slug || articleSlug.value
    errorText.value = ''

    if (next) {
      const query = {
        comment_type: next.comment_type,
        comment_id: String(next.comment_id)
      }
      if (next.token) {
        query.token = next.token
      }
      await router.replace({ path: route.path, query })
    }

    ElMessage.success(res.message || '验证邮件已发送')
  } catch (e) {
    ElMessage.error(e.error || '发送验证邮件失败')
  } finally {
    resending.value = false
  }
}
</script>

<style scoped>
.verification-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f3f6fb 0%, #dce8ff 100%);
  padding: 20px;
}

.card {
  background: #fff;
  border-radius: 16px;
  padding: 40px;
  width: 100%;
  max-width: 420px;
  box-shadow: 0 20px 60px rgba(24, 66, 148, 0.12);
}

.title {
  font-size: 28px;
  font-weight: 600;
  text-align: center;
  margin-bottom: 16px;
  color: #23314d;
}

.desc {
  text-align: center;
  color: #5b6780;
  margin-bottom: 24px;
  font-size: 14px;
  line-height: 1.7;
}

.actions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.submit-btn {
  width: 100%;
  height: 44px;
  font-size: 16px;
}
</style>
