import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { guestCommentCaptchaAPI } from '@/api'
import { getEmailVerificationToken } from '@/utils/emailVerification'
import { savePendingGuestCommentVerification } from '@/utils/guestCommentVerification'
import { ElMessage } from 'element-plus'

export function useGuestCommentFields() {
  const route = useRoute()
  const router = useRouter()
  const userStore = useUserStore()

  const guestName = ref(localStorage.getItem('guest_comment_name') || '')
  const guestEmail = ref(localStorage.getItem('guest_comment_email') || '')
  const guestCaptchaQuestion = ref('')
  const guestCaptchaToken = ref('')
  const guestCaptchaAnswer = ref('')
  const guestCaptchaLoading = ref(false)

  const showGuestNameInput = computed(() => !userStore.isLoggedIn && userStore.contentSettings.comment_need_login !== 'true')
  const guestEmailVerificationEnabled = computed(() => (
    !userStore.isLoggedIn &&
    userStore.contentSettings.comment_need_login !== 'true' &&
    userStore.contentSettings.guest_comment_email_verification_enabled === 'true'
  ))
  const guestCaptchaEnabled = computed(() => (
    !userStore.isLoggedIn &&
    userStore.contentSettings.comment_need_login !== 'true' &&
    userStore.contentSettings.guest_comment_captcha_enabled !== 'false'
  ))
  const guestCommentCooldownSeconds = computed(() => {
    const seconds = Number(userStore.contentSettings.guest_comment_cooldown_seconds)
    return Number.isFinite(seconds) && seconds >= 0 ? seconds : 30
  })
  const guestCommentDuplicateWindowMinutes = computed(() => {
    const minutes = Number(userStore.contentSettings.guest_comment_duplicate_window_minutes)
    return Number.isFinite(minutes) && minutes >= 0 ? minutes : 10
  })
  const guestCommentHint = computed(() => {
    if (!showGuestNameInput.value) {
      return ''
    }

    const hints = []
    if (guestCommentCooldownSeconds.value > 0) {
      hints.push(`游客评论提交后需等待 ${guestCommentCooldownSeconds.value} 秒才能再次发表评论`)
    }
    if (guestCommentDuplicateWindowMinutes.value > 0) {
      hints.push(`相同内容在 ${guestCommentDuplicateWindowMinutes.value} 分钟内不能重复提交`)
    }
    if (guestEmailVerificationEnabled.value) {
      hints.push('提交后需点击邮箱中的验证链接，验证通过后才会公开显示')
    }

    return hints.join('；')
  })

  const ensureGuestName = () => {
    if (!showGuestNameInput.value) {
      return true
    }

    const trimmed = guestName.value.trim()
    if (!trimmed) {
      ElMessage.warning('请输入你的称呼')
      return false
    }

    guestName.value = trimmed.slice(0, 50)
    localStorage.setItem('guest_comment_name', guestName.value)
    return true
  }

  const ensureGuestEmail = () => {
    if (!guestEmailVerificationEnabled.value) {
      return true
    }

    const trimmed = guestEmail.value.trim()
    if (!trimmed) {
      ElMessage.warning('请输入邮箱')
      return false
    }

    const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    if (!emailPattern.test(trimmed)) {
      ElMessage.warning('请输入有效邮箱')
      return false
    }

    guestEmail.value = trimmed
    localStorage.setItem('guest_comment_email', guestEmail.value)
    return true
  }

  const clearGuestCaptcha = () => {
    guestCaptchaQuestion.value = ''
    guestCaptchaToken.value = ''
    guestCaptchaAnswer.value = ''
  }

  const loadGuestCaptcha = async (force = false) => {
    if (!guestCaptchaEnabled.value) {
      clearGuestCaptcha()
      return
    }

    if (!force && guestCaptchaToken.value && guestCaptchaQuestion.value) {
      return
    }

    guestCaptchaLoading.value = true
    try {
      const res = await guestCommentCaptchaAPI.get()
      if (res?.enabled === false) {
        clearGuestCaptcha()
        return
      }

      guestCaptchaQuestion.value = res?.question || ''
      guestCaptchaToken.value = res?.token || ''
      guestCaptchaAnswer.value = ''
    } catch (e) {
      clearGuestCaptcha()
      ElMessage.error('加载验证码失败')
    } finally {
      guestCaptchaLoading.value = false
    }
  }

  const refreshGuestCaptcha = async () => {
    await loadGuestCaptcha(true)
  }

  const ensureGuestCaptcha = async () => {
    if (!guestCaptchaEnabled.value) {
      return true
    }

    if (!guestCaptchaQuestion.value || !guestCaptchaToken.value) {
      await loadGuestCaptcha(true)
    }

    if (!guestCaptchaToken.value) {
      ElMessage.warning('验证码尚未准备好，请稍后重试')
      return false
    }

    const trimmed = guestCaptchaAnswer.value.trim()
    if (!trimmed) {
      ElMessage.warning('请输入验证码答案')
      return false
    }

    guestCaptchaAnswer.value = trimmed
    return true
  }

  const withGuestCommentPayload = async (payload) => {
    let nextPayload = payload

    if (showGuestNameInput.value) {
      if (!ensureGuestName()) {
        return null
      }
      nextPayload = {
        ...nextPayload,
        guest_name: guestName.value
      }
    }

    if (guestEmailVerificationEnabled.value) {
      if (!ensureGuestEmail()) {
        return null
      }
      nextPayload = {
        ...nextPayload,
        guest_email: guestEmail.value
      }
    }

    if (guestCaptchaEnabled.value) {
      if (!(await ensureGuestCaptcha())) {
        return null
      }
      nextPayload = {
        ...nextPayload,
        captcha_token: guestCaptchaToken.value,
        captcha_answer: guestCaptchaAnswer.value
      }
    }

    return nextPayload
  }

  const getCommentSuccessMessage = (res, defaultMessage) => {
    if (res?.guest_email_verification_required) {
      if (res?.pending_review || res?.comment?.review_state === 'pending') {
        return '请先验证邮箱，验证通过后会进入审核'
      }

      return '请查收验证邮件，验证通过后显示'
    }

    if (res?.pending_review || res?.comment?.status === 0) {
      return '已提交，审核通过后显示'
    }

    return defaultMessage
  }

  const persistGuestCommentVerification = (res, commentType) => {
    if (!res?.guest_email_verification_required || !res?.comment?.id || !commentType) {
      return null
    }

    return savePendingGuestCommentVerification({
      comment_type: commentType,
      comment_id: res.comment.id,
      email: res.email || guestEmail.value,
      article_slug: route.params.slug,
      token: getEmailVerificationToken(res.verify_url)
    })
  }

  const maybeRedirectToGuestCommentVerification = (res, commentType) => {
    if (!res?.guest_email_verification_required) {
      return false
    }

    const pendingVerification = persistGuestCommentVerification(res, commentType)
    if (!pendingVerification) {
      return false
    }

    const query = {
      comment_type: pendingVerification.comment_type,
      comment_id: String(pendingVerification.comment_id)
    }
    if (pendingVerification.token) {
      query.token = pendingVerification.token
    }

    router.push({ path: '/guest-comment/email-verification/confirm', query })
    return true
  }

  return {
    guestName,
    guestEmail,
    guestCaptchaQuestion,
    guestCaptchaAnswer,
    guestCaptchaLoading,
    guestCaptchaEnabled,
    showGuestNameInput,
    guestEmailVerificationEnabled,
    guestCommentHint,
    refreshGuestCaptcha,
    loadGuestCaptcha,
    clearGuestCaptcha,
    withGuestCommentPayload,
    getCommentSuccessMessage,
    maybeRedirectToGuestCommentVerification
  }
}
