<template>
  <div class="article-edit-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ isEdit ? '编辑文章' : '新建文章' }}</span>
          <div>
            <el-button @click="saveDraft" :loading="saving">保存草稿</el-button>
            <el-button type="primary" @click="publish" :loading="publishing">发布</el-button>
          </div>
        </div>
      </template>

      <el-form :model="form" label-width="92px">
        <div class="form-grid">
          <div class="form-main">
            <el-form-item label="标题">
              <el-input v-model="form.title" placeholder="请输入文章标题" />
            </el-form-item>
            <el-form-item label="别名">
              <el-input v-model="form.slug" placeholder="URL别名（可选）" />
            </el-form-item>
            <el-form-item label="内容">
              <div class="editor-shell">
                <div class="editor-pane">
                  <div class="pane-header">
                    <span>Markdown</span>
                    <div class="editor-stats">
                      <span>{{ wordCount }} 字</span>
                      <span>{{ readingMinutes }} 分钟阅读</span>
                    </div>
                  </div>
                  <el-input
                    v-model="form.content"
                    type="textarea"
                    :rows="24"
                    resize="none"
                    placeholder="使用 Markdown 格式编写内容"
                  />
                </div>
                <div class="editor-pane preview-pane">
                  <div class="pane-header">
                    <span>实时预览</span>
                    <span class="preview-hint">支持代码块高亮</span>
                  </div>
                  <div v-if="renderedContent" class="preview-content" v-html="renderedContent"></div>
                  <el-empty v-else description="开始输入后在这里预览文章" />
                </div>
              </div>
            </el-form-item>
          </div>

          <div class="form-sidebar">
            <el-form-item label="分类">
              <el-select v-model="form.category_id" placeholder="选择分类" style="width: 100%">
                <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="标签">
              <el-select v-model="form.tag_ids" multiple placeholder="选择标签" style="width: 100%">
                <el-option v-for="tag in tags" :key="tag.id" :label="tag.name" :value="tag.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="精选">
              <el-switch v-model="form.is_featured" :active-value="1" :inactive-value="0" />
            </el-form-item>
            <el-form-item label="封面">
              <el-upload
                class="cover-uploader"
                action=""
                :http-request="handleCoverUpload"
                :show-file-list="false"
                :before-upload="beforeCoverUpload"
                accept="image/jpeg,image/png,image/gif,image/webp"
              >
                <img v-if="form.cover_image" :src="form.cover_image" class="cover-preview" />
                <el-button v-else type="primary" text>点击上传封面</el-button>
              </el-upload>
              <el-input v-model="form.cover_image" placeholder="或输入封面图片URL" style="margin-top: 8px" />
            </el-form-item>
            <el-form-item label="摘要">
              <div class="summary-tools">
                <el-button text type="primary" @click="generateSummary">自动生成</el-button>
              </div>
              <el-input v-model="form.summary" type="textarea" :rows="5" placeholder="文章摘要（可选）" />
            </el-form-item>
          </div>
        </div>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { marked } from 'marked'
import hljs from 'highlight.js'
import { articleAPI, adminAPI, uploadAPI } from '@/api'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()

const isEdit = computed(() => !!route.params.id)
const saving = ref(false)
const publishing = ref(false)

const form = reactive({
  title: '',
  slug: '',
  content: '',
  summary: '',
  cover_image: '',
  category_id: null,
  tag_ids: [],
  is_draft: 1,
  is_featured: 0
})

const categories = ref([])
const tags = ref([])

marked.setOptions({
  highlight: function(code, lang) {
    if (lang && hljs.getLanguage(lang)) {
      return hljs.highlight(code, { language: lang }).value
    }
    return hljs.highlightAuto(code).value
  }
})

const renderedContent = computed(() => {
  if (!form.content) return ''
  return marked(form.content)
})

const wordCount = computed(() => form.content.trim() ? form.content.trim().length : 0)
const readingMinutes = computed(() => Math.max(1, Math.ceil(wordCount.value / 500)))

onMounted(async () => {
  await Promise.all([loadCategories(), loadTags()])

  if (isEdit.value) {
    await loadArticle()
  }
})

const loadCategories = async () => {
  try {
    const res = await adminAPI.getCategories()
    categories.value = res || []
  } catch (e) {
    console.error('Failed to load categories:', e)
  }
}

const loadTags = async () => {
  try {
    const res = await adminAPI.getTags()
    tags.value = res || []
  } catch (e) {
    console.error('Failed to load tags:', e)
  }
}

const loadArticle = async () => {
  try {
    const res = await adminAPI.getArticle(route.params.id)
    Object.assign(form, {
      title: res.title,
      slug: res.slug,
      content: res.content,
      summary: res.summary,
      cover_image: res.cover_image,
      category_id: res.category_id,
      tag_ids: res.tags?.map((tag) => tag.id) || [],
      is_draft: res.is_draft,
      is_featured: res.is_featured ?? 0
    })
  } catch (e) {
    ElMessage.error('加载文章失败')
  }
}

const beforeCoverUpload = (file) => {
  const isValidType = ['image/jpeg', 'image/png', 'image/gif', 'image/webp'].includes(file.type)
  if (!isValidType) {
    ElMessage.error('仅支持 JPG/PNG/GIF/WebP 格式')
    return false
  }
  const isLt5M = file.size / 1024 / 1024 < 5
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

const handleCoverUpload = async (options) => {
  const formData = new FormData()
  formData.append('file', options.file)
  try {
    const res = await uploadAPI.uploadImage(formData)
    form.cover_image = res.url
    ElMessage.success('封面上传成功')
  } catch (e) {
    ElMessage.error(e.error || '上传失败')
  }
}

const generateSummary = () => {
  const plainText = form.content
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`([^`]+)`/g, '$1')
    .replace(/!\[.*?\]\(.*?\)/g, ' ')
    .replace(/\[(.*?)\]\(.*?\)/g, '$1')
    .replace(/[#>*_\-\n]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()

  form.summary = plainText.slice(0, 140)
}

const saveArticle = async (isDraft) => {
  if (!form.title.trim()) {
    ElMessage.warning('请输入标题')
    return
  }

  if (!form.content.trim()) {
    ElMessage.warning('请输入文章内容')
    return
  }

  form.is_draft = isDraft ? 1 : 0
  if (!form.summary.trim()) {
    generateSummary()
  }

  try {
    if (isEdit.value) {
      await adminAPI.updateArticle(route.params.id, form)
    } else {
      await articleAPI.create(form)
    }
    ElMessage.success(isDraft ? '保存草稿成功' : '发布成功')
    router.push('/admin/articles')
  } catch (e) {
    ElMessage.error(e.error || '保存失败')
  }
}

const saveDraft = async () => {
  saving.value = true
  await saveArticle(true)
  saving.value = false
}

const publish = async () => {
  publishing.value = true
  await saveArticle(false)
  publishing.value = false
}
</script>

<style scoped>
.article-edit-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.form-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(280px, 360px);
  gap: 24px;
}

.form-main,
.form-sidebar {
  min-width: 0;
}

.editor-shell {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 16px;
  width: 100%;
}

.editor-pane {
  min-width: 0;
}

.pane-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  font-size: 13px;
  color: #666;
}

.editor-stats {
  display: flex;
  gap: 12px;
}

.preview-pane {
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  padding: 12px 14px;
  background: #fafafa;
}

.preview-content {
  min-height: 520px;
  color: #333;
  line-height: 1.8;
  overflow: auto;
}

.preview-content :deep(h1),
.preview-content :deep(h2),
.preview-content :deep(h3),
.preview-content :deep(h4) {
  margin: 20px 0 12px;
}

.preview-content :deep(p) {
  margin-bottom: 14px;
}

.preview-content :deep(pre) {
  background: #1f2430;
  color: #d6deeb;
  padding: 14px;
  border-radius: 8px;
  overflow-x: auto;
}

.preview-content :deep(code) {
  background: #f0f2f5;
  padding: 2px 4px;
  border-radius: 4px;
}

.preview-content :deep(pre code) {
  background: transparent;
  padding: 0;
}

.summary-tools {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 6px;
}

.cover-preview {
  margin-top: 12px;
  width: 100%;
  max-width: 300px;
  border-radius: 8px;
}

.preview-hint {
  color: #999;
}

@media (max-width: 1200px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 900px) {
  .editor-shell {
    grid-template-columns: 1fr;
  }
}
</style>
