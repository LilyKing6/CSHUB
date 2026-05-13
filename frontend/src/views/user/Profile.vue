<template>
  <MainLayout>
    <div class="profile-page">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本信息" name="profile">
          <el-card>
            <el-alert
              v-if="pendingEmail"
              type="warning"
              :closable="false"
              class="pending-email-alert"
              :title="`待验证邮箱：${pendingEmail}`"
              description="新邮箱验证通过后才会生效。"
            >
              <template #default>
                <div class="pending-email-body">
                  <span>新邮箱验证通过后才会生效。</span>
                  <div class="pending-email-actions">
                    <el-button link type="primary" :loading="resendingEmail" @click="resendPendingEmail">
                      重新发送验证邮件
                    </el-button>
                    <el-button link type="danger" :loading="cancelingPendingEmail" @click="cancelPendingEmail">
                      取消变更
                    </el-button>
                  </div>
                </div>
              </template>
            </el-alert>
            <el-form ref="profileFormRef" :model="profileForm" label-width="100px">
              <el-form-item label="用户名">
                <el-input v-model="profileForm.username" disabled />
              </el-form-item>
              <el-form-item label="昵称">
                <el-input v-model="profileForm.nickname" placeholder="请输入昵称" />
              </el-form-item>
              <el-form-item label="邮箱">
                <el-input v-model="profileForm.email" placeholder="请输入邮箱" />
              </el-form-item>
              <el-form-item label="头像">
                <div class="avatar-upload-wrapper">
                  <el-upload
                    class="avatar-uploader"
                    action=""
                    :http-request="handleAvatarUpload"
                    :show-file-list="false"
                    :before-upload="beforeAvatarUpload"
                    accept="image/jpeg,image/png,image/gif,image/webp"
                  >
                    <el-avatar :size="60" :src="profileForm.avatar">
                      {{ profileForm.nickname?.[0] }}
                    </el-avatar>
                    <div class="upload-hint">点击上传</div>
                  </el-upload>
                  <el-input v-model="profileForm.avatar" placeholder="或输入头像URL" class="avatar-url-input" />
                </div>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="updateProfile" :loading="loading">保存</el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </el-tab-pane>

        <el-tab-pane label="修改密码" name="password">
          <el-card>
            <el-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-width="100px">
              <el-form-item label="原密码" prop="oldPassword">
                <el-input v-model="passwordForm.oldPassword" type="password" show-password />
              </el-form-item>
              <el-form-item label="新密码" prop="newPassword">
                <el-input v-model="passwordForm.newPassword" type="password" show-password />
              </el-form-item>
              <el-form-item label="确认密码" prop="confirmPassword">
                <el-input v-model="passwordForm.confirmPassword" type="password" show-password />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="changePassword" :loading="loading">修改密码</el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </el-tab-pane>
      </el-tabs>
    </div>
  </MainLayout>
</template>

<script setup>
import { computed, ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'
import MainLayout from '@/layouts/MainLayout.vue'
import { getEmailVerificationToken } from '@/utils/emailVerification'
import { uploadAPI } from '@/api'

const router = useRouter()
const userStore = useUserStore()
const passwordMinLength = computed(() => Number(userStore.userSettings.password_min_length) || 6)
const pendingEmail = computed(() => userStore.user?.pending_email || '')

const activeTab = ref('profile')
const loading = ref(false)
const resendingEmail = ref(false)
const cancelingPendingEmail = ref(false)

const profileFormRef = ref()
const profileForm = reactive({
  username: '',
  nickname: '',
  email: '',
  avatar: ''
})

const passwordFormRef = ref()
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const syncProfileForm = (user) => {
  profileForm.username = user?.username || ''
  profileForm.nickname = user?.nickname || ''
  profileForm.email = user?.email || ''
  profileForm.avatar = user?.avatar || ''
}

const validateConfirmPassword = (rule, value, callback) => {
  if (value !== passwordForm.newPassword) {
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

const passwordRules = {
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { validator: validatePasswordLength, trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

onMounted(() => {
  syncProfileForm(userStore.user)
})

const updateProfile = async () => {
  loading.value = true
  try {
    const res = await userStore.updateProfile({
      nickname: profileForm.nickname,
      email: profileForm.email,
      avatar: profileForm.avatar
    })

    if (res.email_verification_required && res.pending_email) {
      syncProfileForm(res.user)
      const token = getEmailVerificationToken(res.verify_url)
      if (token) {
        ElMessage.success(res.message || '验证链接已生成，请完成邮箱验证')
        router.push({ path: '/email-verification/confirm', query: { token } })
        return
      }

      ElMessage.success(res.message || '资料已更新，请查收验证邮件')
      return
    }

    syncProfileForm(res.user || userStore.user)
    ElMessage.success(res.message || '更新成功')
  } catch (e) {
    ElMessage.error(e.error || '更新失败')
  } finally {
    loading.value = false
  }
}

const resendPendingEmail = async () => {
  if (!pendingEmail.value) {
    return
  }

  resendingEmail.value = true
  try {
    const res = await userStore.resendEmailVerification(pendingEmail.value)
    const token = getEmailVerificationToken(res.verify_url)
    if (token) {
      ElMessage.success(res.message || '验证链接已生成，请完成邮箱验证')
      router.push({ path: '/email-verification/confirm', query: { token } })
      return
    }

    ElMessage.success(res.message || '验证邮件已发送')
  } catch (e) {
    ElMessage.error(e.error || '发送验证邮件失败')
  } finally {
    resendingEmail.value = false
  }
}

const cancelPendingEmail = async () => {
  cancelingPendingEmail.value = true
  try {
    const res = await userStore.cancelPendingEmailChange()
    syncProfileForm(res.user || userStore.user)
    ElMessage.success(res.message || '已取消待验证邮箱变更')
  } catch (e) {
    ElMessage.error(e.error || '取消失败')
  } finally {
    cancelingPendingEmail.value = false
  }
}

const beforeAvatarUpload = (file) => {
  const isValidType = ['image/jpeg', 'image/png', 'image/gif', 'image/webp'].includes(file.type)
  if (!isValidType) {
    ElMessage.error('仅支持 JPG/PNG/GIF/WebP 格式')
    return false
  }
  const isLt5M = file.size / 1024 / 1024 < 5
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过 5MB')
    return false
  }
  return true
}

const handleAvatarUpload = async (options) => {
  const formData = new FormData()
  formData.append('file', options.file)
  try {
    const res = await uploadAPI.uploadImage(formData)
    profileForm.avatar = res.url
    ElMessage.success('头像上传成功')
  } catch (e) {
    ElMessage.error(e.error || '上传失败')
  }
}

const changePassword = async () => {
  const valid = await passwordFormRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.changePassword({
      old_password: passwordForm.oldPassword,
      new_password: passwordForm.newPassword
    })
    ElMessage.success('密码修改成功')
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
  } catch (e) {
    ElMessage.error(e.error || '修改失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.profile-page {
  max-width: 600px;
  margin: 0 auto;
}

.pending-email-alert {
  margin-bottom: 16px;
}

.pending-email-body {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.pending-email-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.avatar-upload-wrapper {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.avatar-uploader {
  display: flex;
  flex-direction: column;
  align-items: center;
  cursor: pointer;
}

.upload-hint {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}

.avatar-url-input {
  flex: 1;
  margin-top: 4px;
}
</style>
