<template>
  <aside class="article-toc" v-if="items.length">
    <div class="toc-sticky">
      <h4>目录</h4>
      <ul class="toc-list">
        <li
          v-for="item in items"
          :key="item.id"
          :class="['toc-item', `level-${item.level}`, { active: activeId === item.id }]"
          @click="$emit('scrollTo', item.id)"
        >
          {{ item.text }}
        </li>
      </ul>
    </div>
  </aside>
</template>

<script setup>
defineProps({
  items: {
    type: Array,
    default: () => []
  },
  activeId: {
    type: String,
    default: ''
  }
})

defineEmits(['scrollTo'])
</script>

<style scoped>
.article-toc {
  width: 200px;
  flex-shrink: 0;
}

.toc-sticky {
  position: sticky;
  top: 80px;
}

.toc-sticky h4 {
  font-size: 14px;
  color: #333;
  margin-bottom: 12px;
}

.toc-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.toc-item {
  font-size: 13px;
  color: #666;
  padding: 6px 0;
  cursor: pointer;
  transition: color 0.2s;
}

.toc-item:hover,
.toc-item.active {
  color: #409eff;
}

.toc-item.level-2 {
  padding-left: 16px;
}

.toc-item.level-3 {
  padding-left: 32px;
  font-size: 12px;
}

@media (max-width: 768px) {
  .article-toc {
    display: none;
  }
}
</style>
