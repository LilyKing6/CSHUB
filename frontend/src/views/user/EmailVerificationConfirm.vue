<template>
  <div class="email-verification-page">
    <div class="card">
      <h1 class="title">验证邮箱</h1>
      <p class="desc">{{ statusText }}</p>
      <el-button type="primary" :loading="loading" @click="handleVerify" class="submit-btn">
        {{ actionText }}
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const loading = ref(false)
const verified = ref(false)

const statusText = computed(() => {
  if (verified.value) {
    return userStore.isLoggedIn ? '邮箱已验证成功，资料中的邮箱信息已更新。' : '邮箱已验证成功，现在可以登录了。'
  }

  return '点击下方按钮完成邮箱验证。'
})

const actionText = computed(() => {
  if (!verified.value) {
    return '立即验证'
  }

  return userStore.isLoggedIn ? '返回资料' : '前往登录'
})

const handleVerify = async () => {
  if (verified.value) {
    router.push(userStore.isLoggedIn ? '/profile' : '/login')
    return
  }

  const token = route.query.token
  if (!token) {
    ElMessage.error('无效的验证链接')
    return
  }

  loading.value = true
  try {
    await userStore.confirmEmailVerification(token)
    if (userStore.isLoggedIn) {
      await userStore.fetchProfile()
    }
    verified.value = true
    ElMessage.success('邮箱验证成功')
  } catch (e) {
    ElMessage.error(e.error || '邮箱验证失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.email-verification-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.card {
  background: #fff;
  border-radius: 16px;
  padding: 40px;
  width: 100%;
  max-width: 400px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}

.title {
  font-size: 28px;
  font-weight: 600;
  text-align: center;
  margin-bottom: 16px;
  color: #333;
}

.desc {
  text-align: center;
  color: #666;
  margin-bottom: 24px;
  font-size: 14px;
}

.submit-btn {
  width: 100%;
  height: 44px;
  font-size: 16px;
}
</style>
