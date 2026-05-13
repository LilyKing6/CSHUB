<template>
  <div class="register-page">
    <div class="register-card">
      <h1 class="title">注册</h1>
      <el-form v-if="registrationEnabled" ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="请输入用户名（3-50个字符）" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="form.password" type="password" :placeholder="`请输入密码（至少${passwordMinLength}位）`" show-password />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="form.confirmPassword" type="password" placeholder="请再次输入密码" show-password @keyup.enter="handleSubmit" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="handleSubmit" class="submit-btn">注册</el-button>
        </el-form-item>
      </el-form>
      <el-empty v-else description="站点当前已关闭注册" />
      <div class="footer-links">
        <el-link type="primary" @click="$router.push('/login')">已有账号？立即登录</el-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import { getEmailVerificationToken } from '@/utils/emailVerification'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref()
const loading = ref(false)

const form = reactive({
  username: '',
  email: '',
  password: '',
  confirmPassword: ''
})

const registrationEnabled = computed(() => userStore.userSettings.registration_enabled !== false)
const passwordMinLength = computed(() => Number(userStore.userSettings.password_min_length) || 6)

onMounted(async () => {
  if (Object.keys(userStore.userSettings || {}).length === 0) {
    await userStore.fetchUserSettings()
  }
})

const validateConfirmPassword = (rule, value, callback) => {
  if (value !== form.password) {
    callback(new Error('两次输入密码不一致'))
  } else {
    callback()
  }
}

const validatePasswordLength = (rule, value, callback) => {
  if (!value || value.length < passwordMinLength.value) {
    callback(new Error(`密码至少${passwordMinLength.value}位`))
    return
  }

  callback()
}

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度在 3 到 50 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { validator: validatePasswordLength, trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

const handleSubmit = async () => {
  if (!registrationEnabled.value) {
    ElMessage.warning('当前站点已关闭注册')
    return
  }

  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const res = await userStore.register({
      username: form.username,
      email: form.email,
      password: form.password
    })

    if (res.email_verification_required) {
      const token = getEmailVerificationToken(res.verify_url)

      if (token) {
        ElMessage.success(res.message || '验证链接已生成，请完成邮箱验证')
        router.push({ path: '/email-verification/confirm', query: { token } })
        return
      }

      ElMessage.success(res.message || '注册成功，请查收验证邮件后登录')
      router.push('/login')
      return
    }

    ElMessage.success('注册成功，请登录')
    router.push('/login')
  } catch (e) {
    ElMessage.error(e.error || '注册失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.register-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.register-card {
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
  justify-content: center;
  margin-top: 16px;
}
</style>
