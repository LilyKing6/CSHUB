<template>
  <MainLayout>
    <div class="search-page">
      <div class="search-header">
        <h1>搜索结果</h1>
        <p class="search-keyword" v-if="keyword">关键词: "{{ keyword }}"</p>
      </div>

      <div v-loading="loading" class="search-results">
        <div v-if="!loading && articles.length === 0" class="empty-state">
          <el-empty :description="emptyDescription" />
        </div>

        <div v-for="article in articles" :key="article.id" class="result-item" @click="goToArticle(article.slug)">
          <h3 class="result-title">{{ article.title }}</h3>
          <p class="result-summary">{{ article.summary || article.title }}</p>
          <div class="result-meta">
            <span class="author">{{ article.author?.nickname || article.author?.username }}</span>
            <span class="date">{{ formatDate(article.created_at) }}</span>
            <span class="views">{{ article.view_count }} 阅读</span>
          </div>
        </div>
      </div>

      <div v-if="total > pageSize" class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="prev, pager, next"
          @current-change="handleSearch"
        />
      </div>
    </div>
  </MainLayout>
</template>

<script setup>
import { computed, ref, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { searchAPI } from '@/api'
import { useUserStore } from '@/stores/user'
import MainLayout from '@/layouts/MainLayout.vue'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const loading = ref(false)
const articles = ref([])
const keyword = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const searchEnabled = computed(() => userStore.searchSettings.search_enabled !== false)
const emptyDescription = computed(() => {
  if (!searchEnabled.value) {
    return '搜索功能已关闭'
  }

  return keyword.value ? '未找到相关文章' : '请输入搜索关键词'
})

onMounted(async () => {
  if (Object.keys(userStore.searchSettings || {}).length === 0) {
    await userStore.fetchSearchSettings()
  }

  if (!searchEnabled.value) {
    return
  }

  if (route.query.keyword) {
    keyword.value = route.query.keyword
    handleSearch()
  }
})

watch(() => route.query.keyword, (newKeyword) => {
  if (!searchEnabled.value) {
    articles.value = []
    total.value = 0
    return
  }

  if (newKeyword) {
    keyword.value = newKeyword
    currentPage.value = 1
    handleSearch()
  }
})

const handleSearch = async () => {
  if (!searchEnabled.value) {
    articles.value = []
    total.value = 0
    return
  }

  if (!keyword.value.trim()) return
  
  loading.value = true
  try {
    const res = await searchAPI.search({
      keyword: keyword.value,
      page: currentPage.value,
      page_size: pageSize.value
    })
    articles.value = res.list || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error(e.error || '搜索失败')
  } finally {
    loading.value = false
  }
}

const goToArticle = (slug) => {
  router.push(`/article/${slug}`)
}

const formatDate = (date) => {
  if (!date) return ''
  return new Date(date).toLocaleDateString('zh-CN')
}
</script>

<style scoped>
.search-page {
  max-width: 800px;
  margin: 0 auto;
}

.search-header {
  margin-bottom: 32px;
}

.search-header h1 {
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 8px;
}

.search-keyword {
  color: #666;
  font-size: 16px;
}

.search-results {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
}

.result-item {
  padding: 20px;
  border-bottom: 1px solid #eee;
  cursor: pointer;
  transition: background 0.2s;
}

.result-item:hover {
  background: #f9f9f9;
}

.result-item:last-child {
  border-bottom: none;
}

.result-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.result-summary {
  font-size: 14px;
  color: #666;
  line-height: 1.6;
  margin-bottom: 12px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.result-meta {
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: #999;
}

.pagination {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}

.empty-state {
  padding: 40px 0;
}
</style>
