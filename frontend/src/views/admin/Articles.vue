<template>
  <div class="articles-page">
    <div class="toolbar">
      <el-button type="primary" @click="$router.push('/admin/articles/create')">
        <el-icon><Plus /></el-icon>新建文章
      </el-button>
      <el-select v-model="filterStatus" placeholder="筛选状态" clearable style="width: 120px; margin-left: 12px">
        <el-option label="全部" value="" />
        <el-option label="已发布" :value="0" />
        <el-option label="草稿" :value="1" />
      </el-select>
    </div>

    <el-table :data="articles" v-loading="loading" style="width: 100%">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
      <el-table-column prop="category.name" label="分类" width="100" />
      <el-table-column label="标签" width="150">
        <template #default="{ row }">
          <el-tag v-for="tag in row.tags" :key="tag.id" size="small" style="margin-right: 4px">{{ tag.name }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="author.username" label="作者" width="100" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.is_draft ? 'info' : 'success'">{{ row.is_draft ? '草稿' : '已发布' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="view_count" label="浏览" width="80" />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="editArticle(row.id)">编辑</el-button>
          <el-button type="primary" link @click="viewArticle(row.slug)">查看</el-button>
          <el-button type="danger" link @click="deleteArticle(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="loadArticles"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { articleAPI, adminAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()

const loading = ref(false)
const articles = ref([])
const currentPage = ref(1)
const pageSize = ref(15)
const total = ref(0)
const filterStatus = ref('')

onMounted(() => {
  loadArticles()
})

watch(filterStatus, () => {
  currentPage.value = 1
  loadArticles()
})

const loadArticles = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }
    if (filterStatus.value !== '') {
      params.is_draft = filterStatus.value
    }
    const res = await adminAPI.getArticles(params)
    articles.value = res.list || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const editArticle = (id) => {
  router.push(`/admin/articles/${id}/edit`)
}

const viewArticle = (slug) => {
  window.open(`/article/${slug}`, '_blank')
}

const deleteArticle = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这篇文章吗？', '提示', { type: 'warning' })
    await adminAPI.deleteArticle(id)
    ElMessage.success('删除成功')
    loadArticles()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped>
.articles-page {
  padding: 20px;
}

.toolbar {
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
