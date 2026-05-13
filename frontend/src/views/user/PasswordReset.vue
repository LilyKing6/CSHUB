<template>
  <div class="password-reset-page">
    <div class="card">
      <h1 class="title">找回密码</h1>
      <p class="desc">请输入您的邮箱地址，我们将发送密码重置链接到您的邮箱。</p>
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" placeholder="请输入注册邮箱" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="handleSubmit" class="submit-btn">发送重置链接</el-button>
        </el-form-item>
      </el-form>
      <div class="footer-links">
        <el-link type="primary" @click="$router.push('/login')">返回登录</el-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref()
const loading = ref(false)

const form = reactive({
  email: ''
})

const rules = {
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ]
}

const handleSubmit = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const res = await userStore.requestPasswordReset(form.email)
    if (res.reset_url) {
      const url = new URL(res.reset_url)
      const token = url.searchParams.get('token')
      if (token) {
        await ElMessageBox.alert('开发模式下未发送邮件，已直接为你打开重置流程。', '重置链接已生成', {
          confirmButtonText: '继续'
        })
        router.push({ path: '/password-reset/confirm', query: { token } })
        return
      }
    }
    ElMessage.success('重置链接已发送到您的邮箱')
    router.push('/login')
  } catch (e) {
    ElMessage.error(e.error || '发送失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.password-reset-page {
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

.footer-links {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}
</style>
