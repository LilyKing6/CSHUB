<template>
  <div class="layout">
    <el-container>
      <el-header class="header">
        <div class="header-content">
          <div class="logo" @click="$router.push('/')">
            <img v-if="siteInfo.site_logo" :src="siteInfo.site_logo" alt="logo" />
            <span v-else>{{ siteInfo.site_name || 'CSHub' }}</span>
          </div>
          
          <el-menu
            mode="horizontal"
            :default-active="activeMenu"
            :ellipsis="false"
            class="nav-menu"
            router
          >
            <el-menu-item index="/">首页</el-menu-item>
            <el-menu-item v-for="cat in categories" :key="cat.id" :index="`/category/${cat.slug}`">
              {{ cat.name }}
            </el-menu-item>
          </el-menu>

	          <div class="header-right">
	            <el-autocomplete
	              v-model="searchKeyword"
	              :placeholder="searchEnabled ? '搜索文章...' : '搜索已关闭'"
	              class="search-input"
	              :disabled="!searchEnabled"
	              :fetch-suggestions="fetchSearchSuggestions"
	              :trigger-on-focus="false"
	              @keyup.enter="handleSearch"
	              @select="handleSuggestionSelect"
            />

            <template v-if="userStore.isLoggedIn">
              <el-dropdown @command="handleUserCommand">
                <div class="user-info">
                  <el-avatar :size="32" :src="userStore.user.avatar">
                    {{ userStore.user.nickname?.[0] || userStore.user.username?.[0] }}
                  </el-avatar>
                  <span class="username">{{ userStore.user.nickname || userStore.user.username }}</span>
                </div>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                    <el-dropdown-item v-if="userStore.isAdmin" command="admin">管理后台</el-dropdown-item>
                    <el-dropdown-item command="logout">退出登录</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
	            </template>
	            <template v-else>
	              <el-button text @click="$router.push('/login')">登录</el-button>
	              <el-button v-if="registrationEnabled" type="primary" @click="$router.push('/register')">注册</el-button>
	            </template>
	          </div>
	        </div>
      </el-header>

      <el-main class="main-content">
        <slot />
      </el-main>

      <el-footer class="footer">
        <div class="footer-content">
          <p>{{ siteInfo.site_copyright || '© 2024 CSHub. All rights reserved.' }}</p>
        </div>
      </el-footer>
    </el-container>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { categoryAPI, searchAPI } from '@/api'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const searchKeyword = ref('')
const categories = ref([])

const siteInfo = computed(() => userStore.siteInfo)
const activeMenu = computed(() => route.path)
const registrationEnabled = computed(() => userStore.userSettings.registration_enabled !== false)
const searchEnabled = computed(() => userStore.searchSettings.search_enabled !== false)
const searchSuggestionsEnabled = computed(() => userStore.searchSettings.search_suggestion_enabled !== false)

onMounted(async () => {
  try {
    const res = await categoryAPI.getList()
    categories.value = res || []
  } catch (e) {
    console.error('Failed to load categories:', e)
  }
})

watch(
  () => route.query.keyword,
  (keyword) => {
    searchKeyword.value = typeof keyword === 'string' ? keyword : ''
  },
  { immediate: true }
)

const handleSearch = () => {
  if (!searchEnabled.value) {
    ElMessage.warning('搜索功能已关闭')
    return
  }

  if (searchKeyword.value.trim()) {
    router.push({ name: 'Search', query: { keyword: searchKeyword.value } })
  }
}

const fetchSearchSuggestions = async (queryString, callback) => {
  if (!searchSuggestionsEnabled.value || !queryString.trim()) {
    callback([])
    return
  }

  try {
    const suggestions = await searchAPI.suggestions({
      keyword: queryString,
      limit: 8
    })
    callback((suggestions || []).map((item) => ({ value: item })))
  } catch (e) {
    callback([])
  }
}

const handleSuggestionSelect = (item) => {
  searchKeyword.value = item.value
  handleSearch()
}

const handleUserCommand = (command) => {
  if (command === 'profile') {
    router.push('/profile')
  } else if (command === 'admin') {
    router.push('/admin')
  } else if (command === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/')
  }
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  padding: 0;
  position: sticky;
  top: 0;
  z-index: 1000;
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  height: 60px;
  display: flex;
  align-items: center;
  padding: 0 20px;
}

.logo {
  font-size: 20px;
  font-weight: bold;
  color: #409eff;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
}

.logo img {
  height: 36px;
}

.nav-menu {
  flex: 1;
  margin-left: 40px;
  border-bottom: none;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.search-input {
  width: 200px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.username {
  font-size: 14px;
}

.main-content {
  flex: 1;
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 24px 20px;
}

.footer {
  background: #fff;
  padding: 20px;
  text-align: center;
  border-top: 1px solid #eee;
}

.footer-content {
  color: #666;
  font-size: 14px;
}

@media (max-width: 768px) {
  .nav-menu {
    display: none;
  }
  
  .search-input {
    width: 140px;
  }
}
</style>
