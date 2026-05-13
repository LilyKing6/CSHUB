<template>
  <div v-if="show" class="scope-banner">
    <div class="scope-text">
      <strong>当前定位：</strong>
      <span>{{ scopeText }}</span>
    </div>
    <div class="scope-actions">
      <el-button v-if="showExpandToArticle" link type="primary" @click="$emit('expand')">查看该文章全部评论</el-button>
      <el-button link @click="$emit('clear')">清除定位</el-button>
    </div>
  </div>
</template>

<script setup>
defineProps({
  show: Boolean,
  scopeText: String,
  showExpandToArticle: Boolean
})

defineEmits(['clear', 'expand'])
</script>

<style scoped>
.scope-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  margin-bottom: 16px;
  background: #f4f8ff;
  border: 1px solid #d9e7ff;
  border-radius: 10px;
}

.scope-text {
  color: #2b4c7e;
  font-size: 14px;
}

.scope-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
