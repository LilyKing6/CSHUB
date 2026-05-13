<template>
  <MainLayout>
    <div class="article-detail" v-loading="loading">
      <template v-if="article.id">
        <ArticleHeader :article="article" @go-to-tag="goToTag" @go-to-category="goToCategory" />

        <div class="article-body">
          <div class="article-content" v-html="renderedContent" ref="contentRef"></div>

          <ArticleToc :items="toc" :active-id="activeHeading" @scroll-to="scrollToHeading" />
        </div>

        <CommentSection
          ref="commentSectionRef"
          :article-id="article.id"
          :article-slug="article.slug"
          :enabled="commentsEnabled"
          :can-comment="canCreateComments"
        />

        <HighlightCommentSection
          ref="highlightSectionRef"
          :article-id="article.id"
          :article-slug="article.slug"
          :enabled="highlightEnabled"
          :can-comment="canCreateComments"
          :content-ref="contentRef"
        />

      </template>
    </div>
  </MainLayout>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import hljs from 'highlight.js'
import { articleAPI } from '@/api'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import MainLayout from '@/layouts/MainLayout.vue'
import ArticleHeader from '@/components/ArticleHeader.vue'
import ArticleToc from '@/components/ArticleToc.vue'
import CommentSection from '@/components/CommentSection.vue'
import HighlightCommentSection from '@/components/HighlightCommentSection.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const article = ref({})
const toc = ref([])
const activeHeading = ref('')
const contentRef = ref(null)
const commentSectionRef = ref(null)
const highlightSectionRef = ref(null)

const commentsEnabled = computed(() => userStore.contentSettings.comment_enabled !== 'false')
const highlightEnabled = computed(() => userStore.contentSettings.highlight_comment_enabled !== 'false')
const commentNeedLogin = computed(() => userStore.contentSettings.comment_need_login === 'true')
const canCreateComments = computed(() => userStore.isLoggedIn || !commentNeedLogin.value)

const goToCategory = (slug) => {
  if (!slug) return
  router.push(`/category/${slug}`)
}

const goToTag = (slug) => {
  if (!slug) return
  router.push(`/tag/${slug}`)
}


marked.setOptions({
  highlight: function(code, lang) {
    if (lang && hljs.getLanguage(lang)) {
      return hljs.highlight(code, { language: lang }).value
    }
    return hljs.highlightAuto(code).value
  }
})

const renderedContent = computed(() => {
  if (!article.value.content) return ''
  return marked(article.value.content)
})

onMounted(async () => {
  await loadPage()
})

watch(
  () => route.params.slug,
  async () => {
    await loadPage()
  }
)

watch([canCreateComments, highlightEnabled], async () => {
  await nextTick()
  setupTextSelection()
})

watch(guestCaptchaEnabled, async (enabled) => {
  if (!enabled) {
    clearGuestCaptcha()
    return
  }

  await loadGuestCaptcha(true)
})

const loadPage = async () => {
  if (Object.keys(userStore.contentSettings || {}).length === 0) {
    await userStore.fetchContentSettings()
  }

  await loadArticle()

  await nextTick()
  generateToc()
}

const loadArticle = async () => {
  loading.value = true
  try {
    const res = await articleAPI.getBySlug(route.params.slug)
    article.value = res
  } catch (e) {
    ElMessage.error('加载文章失败')
  } finally {
    loading.value = false
  }
}

const generateToc = () => {
  if (!contentRef.value) return

  const headings = contentRef.value.querySelectorAll('h1, h2, h3, h4, h5, h6')
  toc.value = Array.from(headings).map((el, index) => {
    const id = `heading-${index}`
    el.id = id
    return {
      id,
      text: el.textContent,
      level: parseInt(el.tagName[1])
    }
  })
}

const scrollToHeading = (id) => {
  const el = document.getElementById(id)
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    activeHeading.value = id
  }
}
</script>

<style scoped>
.article-detail {
  background: #fff;
  border-radius: 12px;
  padding: 40px;
}

.article-body {
  display: flex;
  gap: 40px;
}

.article-content {
  flex: 1;
  font-size: 16px;
  line-height: 1.8;
  color: #333;
}

.article-content :deep(h1),
.article-content :deep(h2),
.article-content :deep(h3),
.article-content :deep(h4) {
  margin-top: 32px;
  margin-bottom: 16px;
  font-weight: 600;
}

.article-content :deep(p) {
  margin-bottom: 16px;
}

.article-content :deep(code) {
  background: #f5f5f5;
  padding: 2px 6px;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
  font-size: 14px;
}

.article-content :deep(pre) {
  background: #282c34;
  padding: 16px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 16px 0;
}

.article-content :deep(pre code) {
  background: none;
  padding: 0;
  color: #abb2bf;
}

.article-content :deep(blockquote) {
  border-left: 4px solid #409eff;
  padding-left: 16px;
  margin: 16px 0;
  color: #666;
}

.article-content :deep(img) {
  max-width: 100%;
  border-radius: 8px;
}

.article-content :deep(mark.article-highlight-marker) {
  background: rgba(255, 214, 10, 0.35);
  border-radius: 3px;
  padding: 0 2px;
}

.article-content :deep(mark.article-highlight-marker.is-active) {
  background: rgba(64, 158, 255, 0.32);
}

@media (max-width: 768px) {
  .article-detail {
    padding: 20px;
  }

  .article-body {
    flex-direction: column;
  }
}
</style>
