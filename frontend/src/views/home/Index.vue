<template>
  <div class="home">
    <MainLayout>
      <div class="home-content">
        <section v-if="showFeatured && featuredArticles.length" class="featured-section">
          <h2 class="section-title">推荐文章</h2>
          <div class="featured-grid">
            <div 
              v-for="article in featuredArticles" 
              :key="article.id" 
              class="featured-card"
              @click="goToArticle(article.slug)"
            >
              <div class="card-cover" :style="{ backgroundImage: `url(${article.cover_image || defaultCover})` }"></div>
              <div class="card-content">
                <h3 class="card-title">{{ article.title }}</h3>
                <p class="card-summary">{{ article.summary || article.title }}</p>
                <div class="card-meta">
                  <span class="author">{{ article.author?.nickname || article.author?.username }}</span>
                  <span class="date">{{ formatDate(article.created_at) }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section class="articles-section">
          <div class="section-header">
            <h2 class="section-title">{{ pageTitle }}</h2>
            <div class="filter-tags">
              <el-tag 
                :type="!selectedCategory && !selectedTag ? 'primary' : ''" 
                @click="clearFilters"
                class="filter-tag"
              >
                全部
              </el-tag>
              <el-tag 
                v-for="cat in categories" 
                :key="cat.id"
                :type="selectedCategory === cat.id ? 'primary' : ''"
                @click="filterByCategory(cat.id)"
                class="filter-tag"
              >
                {{ cat.name }}
              </el-tag>
            </div>
          </div>

          <div v-loading="loading" class="articles-list">
            <div v-if="!loading && articles.length === 0" class="empty-state">
              <el-empty description="暂无文章" />
            </div>
            <article 
              v-for="article in articles" 
              :key="article.id" 
              class="article-item"
              @click="goToArticle(article.slug)"
            >
              <div class="article-cover" :style="{ backgroundImage: `url(${article.cover_image || defaultCover})` }"></div>
              <div class="article-info">
                <div class="article-tags" v-if="article.tags?.length">
                  <el-tag size="small" v-for="tag in article.tags" :key="tag.id">{{ tag.name }}</el-tag>
                </div>
                <h3 class="article-title">{{ article.title }}</h3>
                <p class="article-summary">{{ article.summary || article.title }}</p>
                <div class="article-meta">
                  <span class="category" v-if="article.category">{{ article.category.name }}</span>
                  <span class="author">{{ article.author?.nickname || article.author?.username }}</span>
                  <span class="date">{{ formatDate(article.created_at) }}</span>
                  <span class="views"><el-icon><View /></el-icon> {{ article.view_count }}</span>
                </div>
              </div>
            </article>
          </div>

          <div v-if="total > pageSize" class="pagination">
            <el-pagination
              v-model:current-page="currentPage"
              :page-size="pageSize"
              :total="total"
              layout="prev, pager, next"
              @current-change="handlePageChange"
            />
          </div>
        </section>
      </div>
    </MainLayout>
  </div>
</template>

<script setup>
import { computed, ref, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { articleAPI, categoryAPI, tagAPI } from '@/api'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import MainLayout from '@/layouts/MainLayout.vue'
import { formatDate } from '@/utils/format'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const fallbackCover = 'https://picsum.photos/800/400?random=1'

const loading = ref(false)
const articles = ref([])
const featuredArticles = ref([])
const categories = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const selectedCategory = ref(null)
const selectedTag = ref(null)
const activeFilterLabel = ref('')

const defaultCover = computed(() => userStore.contentSettings.default_cover_image || fallbackCover)
const showFeatured = computed(() => route.name === 'Home' && !selectedCategory.value && !selectedTag.value)
const pageTitle = computed(() => {
  if (route.name === 'Category' && activeFilterLabel.value) {
    return `分类: ${activeFilterLabel.value}`
  }
  if (route.name === 'Tag' && activeFilterLabel.value) {
    return `标签: ${activeFilterLabel.value}`
  }
  return '最新文章'
})

onMounted(async () => {
  await loadCategories()
  await refreshView()
})

watch(
  () => [route.name, route.params.slug],
  async () => {
    currentPage.value = 1
    await refreshView()
  }
)

watch(
  () => userStore.contentSettings.article_per_page,
  async (newPageSize) => {
    const nextPageSize = Number(newPageSize) || 10
    if (nextPageSize === pageSize.value) {
      return
    }

    pageSize.value = nextPageSize
    currentPage.value = 1
    await loadArticles()
  }
)

const refreshView = async () => {
  try {
    await syncRouteFilters()
    await Promise.all([
      loadArticles(),
      loadFeatured()
    ])
  } catch (e) {
    ElMessage.error('加载筛选内容失败')
    router.push('/')
  }
}

const syncRouteFilters = async () => {
  selectedCategory.value = null
  selectedTag.value = null
  activeFilterLabel.value = ''

  if (route.name === 'Category' && route.params.slug) {
    const category = await categoryAPI.getBySlug(route.params.slug)
    selectedCategory.value = category.id
    activeFilterLabel.value = category.name
    return
  }

  if (route.name === 'Tag' && route.params.slug) {
    const tag = await tagAPI.getBySlug(route.params.slug)
    selectedTag.value = tag.id
    activeFilterLabel.value = tag.name
  }
}

const loadArticles = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }
    if (selectedCategory.value) {
      params.category_id = selectedCategory.value
    }
    if (selectedTag.value) {
      params.tag_id = selectedTag.value
    }
    const res = await articleAPI.getList(params)
    articles.value = res.list || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载文章失败')
  } finally {
    loading.value = false
  }
}

const loadFeatured = async () => {
  if (!showFeatured.value) {
    featuredArticles.value = []
    return
  }

  try {
    const res = await articleAPI.getFeatured()
    featuredArticles.value = res || []
  } catch (e) {
    console.error('Failed to load featured:', e)
  }
}

const loadCategories = async () => {
  try {
    const res = await categoryAPI.getList()
    categories.value = res || []
  } catch (e) {
    console.error('Failed to load categories:', e)
  }
}

const handlePageChange = (page) => {
  currentPage.value = page
  loadArticles()
}

const filterByCategory = (id) => {
  const category = categories.value.find((item) => item.id === id)
  if (!category) {
    return
  }

  if (selectedCategory.value === id && route.name === 'Category') {
    router.push('/')
    return
  }

  router.push(`/category/${category.slug}`)
}

const clearFilters = () => {
  router.push('/')
}

const goToArticle = (slug) => {
  router.push(`/article/${slug}`)
}
</script>

<style scoped>
.home-content {
  max-width: 100%;
}

.section-title {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 20px;
  color: #333;
}

.featured-section {
  margin-bottom: 40px;
}

.featured-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
}

.featured-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  transition: transform 0.3s, box-shadow 0.3s;
}

.featured-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.card-cover {
  height: 200px;
  background-size: cover;
  background-position: center;
  background-color: #f0f2f5;
}

.card-content {
  padding: 16px;
}

.card-title {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-summary {
  font-size: 14px;
  color: #666;
  margin-bottom: 12px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-meta {
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: #999;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  flex-wrap: wrap;
  gap: 12px;
}

.filter-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-tag {
  cursor: pointer;
}

.articles-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.article-item {
  display: flex;
  gap: 20px;
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.article-item:hover {
  transform: translateX(4px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.article-cover {
  width: 240px;
  height: 160px;
  flex-shrink: 0;
  border-radius: 8px;
  background-size: cover;
  background-position: center;
  background-color: #f0f2f5;
}

.article-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.article-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

.article-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.article-summary {
  flex: 1;
  font-size: 14px;
  color: #666;
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.article-meta {
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: #999;
  margin-top: 12px;
  align-items: center;
}

.category {
  color: #409eff;
}

.views {
  display: flex;
  align-items: center;
  gap: 4px;
}

.pagination {
  margin-top: 30px;
  display: flex;
  justify-content: center;
}

.empty-state {
  padding: 60px 0;
}

@media (max-width: 768px) {
  .featured-grid {
    grid-template-columns: 1fr;
  }
  
  .article-item {
    flex-direction: column;
  }
  
  .article-cover {
    width: 100%;
    height: 180px;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
