<template>
  <div class="login-page">
    <div class="login-card">
      <h1 class="title">登录</h1>
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="用户名或邮箱" prop="usernameOrEmail">
          <el-input v-model="form.usernameOrEmail" placeholder="请输入用户名或邮箱" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="form.password" type="password" placeholder="请输入密码" show-password @keyup.enter="handleSubmit" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="handleSubmit" class="submit-btn">登录</el-button>
        </el-form-item>
      </el-form>
      <div class="footer-links">
        <el-link v-if="registrationEnabled" type="primary" @click="$router.push('/register')">还没有账号？立即注册</el-link>
        <el-link type="primary" @click="$router.push('/password-reset')">忘记密码？</el-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getEmailVerificationToken } from '@/utils/emailVerification'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const registrationEnabled = computed(() => userStore.userSettings.registration_enabled !== false)

const formRef = ref()
const loading = ref(false)

const form = reactive({
  usernameOrEmail: '',
  password: ''
})

const rules = {
  usernameOrEmail: [{ required: true, message: '请输入用户名或邮箱', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

const handleSubmit = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.login(form)
    ElMessage.success('登录成功')
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (e) {
    if (e.email_verification_required && e.email) {
      const shouldResend = await ElMessageBox.confirm(
        '该账号尚未完成邮箱验证，是否现在重新发送验证邮件？',
        '邮箱未验证',
        {
          confirmButtonText: '重新发送',
          cancelButtonText: '稍后再说',
          type: 'warning'
        }
      ).then(() => true).catch(() => false)

      if (!shouldResend) {
        return
      }

      try {
        const res = await userStore.resendEmailVerification(e.email)
        const token = getEmailVerificationToken(res.verify_url)

        if (token) {
          ElMessage.success(res.message || '验证链接已生成，请完成邮箱验证')
          router.push({ path: '/email-verification/confirm', query: { token } })
          return
        }

        ElMessage.success(res.message || '验证邮件已发送，请查收邮箱')
        return
      } catch (resendError) {
        ElMessage.error(resendError.error || '发送验证邮件失败')
        return
      }
    }

    ElMessage.error(e.error || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.login-card {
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
  margin-bottom: 32px;
  color: #333;
}

.submit-btn {
  width: 100%;
  height: 44px;
  font-size: 16px;
}

.footer-links {
  display: flex;
  justify-content: space-between;
  margin-top: 16px;
}
</style>
