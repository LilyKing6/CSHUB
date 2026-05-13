<template>
  <header class="article-header">
    <div class="article-tags" v-if="article.tags?.length">
      <el-tag
        v-for="tag in article.tags"
        :key="tag.id"
        size="small"
        class="article-tag"
        @click="$emit('goToTag', tag.slug)"
      >
        {{ tag.name }}
      </el-tag>
    </div>
    <h1 class="article-title">{{ article.title }}</h1>
    <div class="article-meta">
      <span class="author">
        <el-avatar :size="24" :src="article.author?.avatar">
          {{ article.author?.nickname?.[0] || article.author?.username?.[0] }}
        </el-avatar>
        {{ article.author?.nickname || article.author?.username }}
      </span>
      <span v-if="article.category?.slug" class="article-category" @click="$emit('goToCategory', article.category.slug)">
        {{ article.category.name }}
      </span>
      <span class="date">{{ formatDate(article.created_at) }}</span>
      <span class="views"><el-icon><View /></el-icon> {{ article.view_count }}</span>
    </div>
    <div class="article-cover" v-if="article.cover_image">
      <img :src="article.cover_image" :alt="article.title" />
    </div>
  </header>
</template>

<script setup>
import { formatDate } from '@/utils/format'

defineProps({
  article: {
    type: Object,
    required: true
  }
})

defineEmits(['goToTag', 'goToCategory'])
</script>

<style scoped>
.article-header {
  margin-bottom: 32px;
  border-bottom: 1px solid #eee;
  padding-bottom: 24px;
}

.article-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.article-tag {
  cursor: pointer;
}

.article-title {
  font-size: 32px;
  font-weight: 700;
  line-height: 1.4;
  margin-bottom: 16px;
  color: #333;
}

.article-meta {
  display: flex;
  align-items: center;
  gap: 20px;
  color: #666;
  font-size: 14px;
  flex-wrap: wrap;
}

.author {
  display: flex;
  align-items: center;
  gap: 8px;
}

.views {
  display: flex;
  align-items: center;
  gap: 4px;
}

.article-category {
  color: #409eff;
  cursor: pointer;
}

.article-cover {
  margin-top: 24px;
  border-radius: 8px;
  overflow: hidden;
}

.article-cover img {
  width: 100%;
  height: auto;
}
</style>
