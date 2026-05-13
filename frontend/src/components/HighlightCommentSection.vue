<template>
  <section v-if="enabled" class="highlight-section">
    <h3 class="section-title">划线评论</h3>
    <p class="highlight-tip">{{ tipText }}</p>
    <p v-if="guestCommentHint" class="guest-comment-hint">{{ guestCommentHint }}</p>
    <div v-if="!canComment" class="login-tip">
      <el-button type="primary" @click="goToLogin">登录</el-button> 后可添加划线评论和回复
    </div>

    <div class="highlight-list">
      <div
        v-for="hc in highlightComments"
        :key="hc.id"
        :class="['highlight-item', { active: activeMarkedHighlightId === resolveHighlightKey(hc) }]"
        @click="focusHighlight(resolveHighlightKey(hc))"
      >
        <div class="highlight-text">
          <span class="quote-mark">"</span>
          {{ hc.selected_text }}
          <span class="quote-mark">"</span>
        </div>
        <div class="highlight-comments">
          <div class="highlight-comment-main">
            <div class="comment-header">
              <el-avatar :size="28" :src="hc.user?.avatar">
                {{ getCommentAuthorInitial(hc) }}
              </el-avatar>
              <div class="comment-info">
                <span class="comment-author">{{ getCommentAuthorName(hc) }}</span>
                <span class="comment-date">{{ formatDate(hc.created_at) }}</span>
              </div>
            </div>
            <div class="comment-content">{{ hc.content }}</div>
            <div v-if="canComment" class="comment-actions">
              <el-button type="primary" link @click="toggleHighlightReply(hc.id)">
                {{ activeHighlightReplyId === hc.id ? '取消回复' : '回复' }}
              </el-button>
            </div>
            <div v-if="activeHighlightReplyId === hc.id && canComment" class="reply-editor">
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
                v-model="highlightReplyContent"
                type="textarea"
                :rows="2"
                placeholder="回复这条划线评论..."
              />
              <el-button type="primary" @click="submitHighlightReply(hc)" :loading="highlightReplySubmitting">提交回复</el-button>
            </div>
          </div>
          <div v-if="hc.replies?.length" class="highlight-replies">
            <div v-for="reply in hc.replies" :key="reply.id" class="reply-item">
              <div class="comment-header">
                <el-avatar :size="24" :src="reply.user?.avatar">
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
      </div>
      <el-empty v-if="!highlightComments.length" description="暂无划线评论" />
    </div>

    <el-dialog v-model="showHighlightDialog" title="添加划线评论" width="400px">
      <div class="selected-text-preview">
        <strong>选中内容：</strong>
        <p>{{ selectedText }}</p>
      </div>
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
        v-model="highlightComment"
        type="textarea"
        :rows="3"
        placeholder="写下你的评论..."
      />
      <template #footer>
        <el-button @click="showHighlightDialog = false">取消</el-button>
        <el-button type="primary" @click="submitHighlightComment" :loading="submittingHighlight">提交</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { highlightCommentAPI } from '@/api'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import { formatDate } from '@/utils/format'
import { useGuestCommentFields } from '@/composables/useGuestCommentFields'
import GuestCommentFields from '@/components/GuestCommentFields.vue'

const GUEST_COMMENT_TYPE = 'highlight_comment'
const HIGHLIGHT_PREFIX = 'range:'

const props = defineProps({
  articleId: { type: Number, required: true },
  articleSlug: { type: String, required: true },
  enabled: { type: Boolean, default: true },
  canComment: { type: Boolean, default: true },
  contentRef: { type: Object, default: null }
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

const highlightComments = ref([])
const activeMarkedHighlightId = ref('')
const showHighlightDialog = ref(false)
const selectedText = ref('')
const selectedRange = ref(null)
const highlightComment = ref('')
const submittingHighlight = ref(false)
const activeHighlightReplyId = ref(null)
const highlightReplyContent = ref('')
const highlightReplySubmitting = ref(false)

const tipText = computed(() => (
  props.canComment ? '选中文本即可添加划线评论' : '登录后可添加划线评论'
))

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

const buildHighlightID = ({ start, end }) => `${HIGHLIGHT_PREFIX}${start}:${end}`

const parseHighlightID = (highlightID) => {
  const match = new RegExp(`^${HIGHLIGHT_PREFIX}(\\d+):(\\d+)$`).exec(highlightID || '')
  if (!match) return null
  return { start: Number(match[1]), end: Number(match[2]) }
}

const getHighlightRange = (comment) => {
  const start = Number(comment?.start_offset)
  const end = Number(comment?.end_offset)
  if (Number.isFinite(start) && Number.isFinite(end) && end > start) {
    return { start, end }
  }
  return parseHighlightID(comment?.highlight_id)
}

const resolveHighlightKey = (comment) => {
  if (comment?.highlight_id) return comment.highlight_id
  const range = getHighlightRange(comment)
  return range ? buildHighlightID(range) : ''
}

const clearArticleHighlights = () => {
  if (!props.contentRef) return
  props.contentRef.querySelectorAll('mark.article-highlight-marker').forEach((mark) => {
    const textNode = document.createTextNode(mark.textContent || '')
    const parent = mark.parentNode
    if (!parent) return
    parent.replaceChild(textNode, mark)
    parent.normalize()
  })
}

const wrapHighlightRange = (start, end, highlightID) => {
  if (!props.contentRef || end <= start) return

  const walker = document.createTreeWalker(props.contentRef, NodeFilter.SHOW_TEXT)
  const segments = []
  let currentNode
  let offset = 0

  while ((currentNode = walker.nextNode())) {
    const length = currentNode.textContent?.length || 0
    if (!length) continue

    const nodeStart = offset
    const nodeEnd = offset + length
    const segmentStart = Math.max(start, nodeStart)
    const segmentEnd = Math.min(end, nodeEnd)

    if (segmentStart < segmentEnd) {
      segments.push({ node: currentNode, start: segmentStart - nodeStart, end: segmentEnd - nodeStart })
    }
    offset = nodeEnd
  }

  for (let index = segments.length - 1; index >= 0; index -= 1) {
    const segment = segments[index]
    let target = segment.node
    if (segment.start > 0) target = target.splitText(segment.start)
    if (segment.end - segment.start < target.textContent.length) target.splitText(segment.end - segment.start)
    const mark = document.createElement('mark')
    mark.className = 'article-highlight-marker'
    mark.dataset.highlightId = highlightID
    mark.appendChild(target.cloneNode(true))
    target.parentNode.replaceChild(mark, target)
  }
}

const applyPersistedHighlights = () => {
  if (!props.contentRef) return
  clearArticleHighlights()

  const ranges = Array.from(
    new Map(
      highlightComments.value
        .map((comment) => {
          const range = getHighlightRange(comment)
          const id = resolveHighlightKey(comment)
          if (!range || !id) return null
          return [id, { id, ...range }]
        })
        .filter(Boolean)
    ).values()
  ).sort((left, right) => right.start - left.start)

  ranges.forEach((range) => wrapHighlightRange(range.start, range.end, range.id))

  if (activeMarkedHighlightId.value) {
    focusHighlight(activeMarkedHighlightId.value, false)
  }
}

const focusHighlight = (highlightID, shouldScroll = true) => {
  activeMarkedHighlightId.value = highlightID
  if (!props.contentRef) return

  const markers = Array.from(props.contentRef.querySelectorAll('mark.article-highlight-marker'))
  markers.forEach((node) => node.classList.remove('is-active'))

  const target = markers.find((node) => node.dataset.highlightId === highlightID)
  if (target) target.classList.add('is-active')
  if (target && shouldScroll) target.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

const handleContentMouseUp = () => {
  const selection = window.getSelection()
  const text = selection.toString().trim()
  if (text && text.length > 0) {
    selectedText.value = text
    selectedRange.value = selection.getRangeAt(0)
    showHighlightDialog.value = true
  }
}

const getSelectionOffsets = () => {
  if (!props.contentRef || !selectedRange.value) return null
  const root = props.contentRef
  const range = selectedRange.value.cloneRange()
  if (!root.contains(range.commonAncestorContainer)) return null

  const startRange = document.createRange()
  startRange.selectNodeContents(root)
  startRange.setEnd(range.startContainer, range.startOffset)

  const endRange = document.createRange()
  endRange.selectNodeContents(root)
  endRange.setEnd(range.endContainer, range.endOffset)

  const start = startRange.toString().length
  const end = endRange.toString().length
  if (end <= start) return null
  return { start, end }
}

const loadHighlightComments = async () => {
  if (!props.enabled) {
    highlightComments.value = []
    return
  }
  try {
    const res = await highlightCommentAPI.getByArticle(props.articleSlug)
    highlightComments.value = res || []
    await nextTick()
    applyPersistedHighlights()
  } catch (e) {
    console.error('Failed to load highlight comments:', e)
  }
}

const toggleHighlightReply = (commentID) => {
  if (!props.canComment) { goToLogin(); return }
  if (activeHighlightReplyId.value === commentID) {
    activeHighlightReplyId.value = null
    highlightReplyContent.value = ''
    return
  }
  activeHighlightReplyId.value = commentID
  highlightReplyContent.value = ''
}

const submitHighlightComment = async () => {
  if (!props.canComment) { goToLogin(); return }
  if (!highlightComment.value.trim()) {
    ElMessage.warning('请输入评论内容')
    return
  }

  submittingHighlight.value = true
  try {
    const offsets = getSelectionOffsets()
    if (!offsets) {
      ElMessage.warning('无法识别当前选区，请重新选择文本')
      return
    }

    const highlightID = buildHighlightID(offsets)
    activeMarkedHighlightId.value = highlightID
    const payload = await withGuestCommentPayload({
      article_id: props.articleId,
      highlight_id: highlightID,
      start_offset: offsets.start,
      end_offset: offsets.end,
      selected_text: selectedText.value,
      content: highlightComment.value
    })
    if (!payload) return

    const res = await highlightCommentAPI.create(payload)
    ElMessage.success(getCommentSuccessMessage(res, '评论成功'))
    showHighlightDialog.value = false
    highlightComment.value = ''
    if (maybeRedirectToGuestCommentVerification(res, GUEST_COMMENT_TYPE)) return
    await loadGuestCaptcha(true)
    await loadHighlightComments()
  } catch (e) {
    if (guestCaptchaEnabled.value) await loadGuestCaptcha(true)
    ElMessage.error(e.error || '评论失败')
  } finally {
    submittingHighlight.value = false
  }
}

const submitHighlightReply = async (comment) => {
  if (!props.canComment) { goToLogin(); return }
  if (!highlightReplyContent.value.trim()) {
    ElMessage.warning('请输入回复内容')
    return
  }

  highlightReplySubmitting.value = true
  try {
    const range = getHighlightRange(comment)
    const highlightID = resolveHighlightKey(comment)
    activeMarkedHighlightId.value = highlightID

    const payload = await withGuestCommentPayload({
      article_id: props.articleId,
      highlight_id: highlightID,
      selected_text: comment.selected_text,
      parent_id: comment.id,
      content: highlightReplyContent.value
    })
    if (!payload) return

    if (range) {
      payload.start_offset = range.start
      payload.end_offset = range.end
    }

    const res = await highlightCommentAPI.create(payload)
    ElMessage.success(getCommentSuccessMessage(res, '回复成功'))
    activeHighlightReplyId.value = null
    highlightReplyContent.value = ''
    if (maybeRedirectToGuestCommentVerification(res, GUEST_COMMENT_TYPE)) return
    await loadGuestCaptcha(true)
    await loadHighlightComments()
  } catch (e) {
    if (guestCaptchaEnabled.value) await loadGuestCaptcha(true)
    ElMessage.error(e.error || '回复失败')
  } finally {
    highlightReplySubmitting.value = false
  }
}

const setupTextSelection = () => {
  if (!props.contentRef) return
  props.contentRef.removeEventListener('mouseup', handleContentMouseUp)
  if (!props.canComment || !props.enabled) return
  props.contentRef.addEventListener('mouseup', handleContentMouseUp)
}

onMounted(() => {
  loadGuestCaptcha()
  loadHighlightComments()
  setupTextSelection()
})

onUnmounted(() => {
  if (props.contentRef) {
    props.contentRef.removeEventListener('mouseup', handleContentMouseUp)
  }
})

watch(() => props.articleSlug, () => {
  activeHighlightReplyId.value = null
  highlightReplyContent.value = ''
  activeMarkedHighlightId.value = ''
  loadGuestCaptcha()
  loadHighlightComments()
})

watch([() => props.canComment, () => props.enabled], () => {
  nextTick(setupTextSelection)
})

watch(guestCaptchaEnabled, (enabled) => {
  if (!enabled) return
  loadGuestCaptcha(true)
})

defineExpose({ focusHighlight, loadHighlightComments, applyPersistedHighlights })
</script>

<style scoped>
.highlight-section {
  margin-top: 48px;
  padding-top: 32px;
  border-top: 1px solid #eee;
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 20px;
}

.guest-comment-hint {
  margin-bottom: 12px;
  color: #999;
  font-size: 13px;
}

.login-tip {
  margin-bottom: 24px;
  color: #666;
}

.highlight-tip {
  color: #999;
  font-size: 14px;
  margin-bottom: 16px;
}

.highlight-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.highlight-item {
  cursor: pointer;
}

.highlight-item.active .highlight-text {
  box-shadow: inset 0 0 0 1px #409eff;
}

.highlight-text {
  font-size: 16px;
  color: #333;
  padding: 12px;
  background: #e8f4ff;
  border-radius: 6px;
  margin-bottom: 12px;
  font-style: italic;
}

.quote-mark {
  color: #409eff;
}

.highlight-comments {
  padding-left: 20px;
}

.highlight-comment-main {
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

.highlight-replies {
  margin-top: 16px;
  padding-left: 48px;
}

.reply-item {
  padding: 12px;
  background: #fff;
  border-radius: 6px;
  margin-top: 8px;
}

.selected-text-preview {
  margin-bottom: 16px;
}

.selected-text-preview p {
  background: #f5f5f5;
  padding: 8px;
  border-radius: 4px;
  margin-top: 8px;
}
</style>
