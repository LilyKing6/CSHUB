<template>
  <div class="settings-page">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="基本设置" name="general">
        <el-card>
          <el-form :model="generalForm" label-width="140px">
            <el-form-item label="网站名称">
              <el-input v-model="generalForm.site_name" placeholder="网站名称" />
            </el-form-item>
            <el-form-item label="网站描述">
              <el-input v-model="generalForm.site_description" type="textarea" :rows="3" placeholder="网站描述" />
            </el-form-item>
            <el-form-item label="网站关键词">
              <el-input v-model="generalForm.site_keywords" placeholder="关键词，用逗号分隔" />
            </el-form-item>
            <el-form-item label="网站Logo">
              <el-input v-model="generalForm.site_logo" placeholder="Logo URL" />
              <img v-if="generalForm.site_logo" :src="generalForm.site_logo" class="preview-img" />
            </el-form-item>
            <el-form-item label="网站图标">
              <el-input v-model="generalForm.site_favicon" placeholder="Favicon URL" />
            </el-form-item>
            <el-form-item label="版权信息">
              <el-input v-model="generalForm.site_copyright" placeholder="版权信息" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveGeneral" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="用户设置" name="user">
        <el-card>
          <el-form :model="userForm" label-width="140px">
            <el-form-item label="开放注册">
              <el-switch v-model="userForm.registration_enabled" />
            </el-form-item>
            <el-form-item label="邮箱验证">
              <el-switch v-model="userForm.email_verification_required" />
            </el-form-item>
            <el-form-item label="验证记录保留天数">
              <el-input-number v-model="userForm.email_verification_retention_days" :min="0" :max="3650" />
              <span class="form-help">天，0 表示不自动清理已使用或已过期的用户邮箱验证记录</span>
            </el-form-item>
            <el-form-item label="默认用户角色">
              <el-select v-model="userForm.default_user_role">
                <el-option label="用户" value="user" />
              </el-select>
            </el-form-item>
            <el-form-item label="密码最小长度">
              <el-input-number v-model="userForm.password_min_length" :min="6" :max="32" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveUser" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="内容设置" name="content">
        <el-card>
          <el-form :model="contentForm" label-width="140px">
            <el-form-item label="启用评论">
              <el-switch v-model="contentForm.comment_enabled" />
            </el-form-item>
            <el-form-item label="评论审核">
              <el-switch v-model="contentForm.comment_moderation" />
            </el-form-item>
            <el-form-item label="评论需登录">
              <el-switch v-model="contentForm.comment_need_login" />
            </el-form-item>
            <el-form-item label="游客评论验证码">
              <el-switch v-model="contentForm.guest_comment_captcha_enabled" />
              <span class="form-help">未登录评论时需先完成一道算术题</span>
            </el-form-item>
            <el-form-item label="游客邮箱验证">
              <el-switch v-model="contentForm.guest_comment_email_verification_enabled" />
              <span class="form-help">游客评论后需点击邮件里的链接才能公开显示</span>
            </el-form-item>
            <el-form-item label="验证邮件重发冷却">
              <el-input-number v-model="contentForm.guest_comment_email_resend_cooldown_seconds" :min="0" :max="3600" />
              <span class="form-help">秒，0 表示不限制游客评论验证邮件重发频率</span>
            </el-form-item>
            <el-form-item label="验证记录保留天数">
              <el-input-number v-model="contentForm.guest_comment_email_verification_retention_days" :min="0" :max="3650" />
              <span class="form-help">天，0 表示不自动清理已使用或已过期的游客验证记录</span>
            </el-form-item>
            <el-form-item label="游客评论冷却">
              <el-input-number v-model="contentForm.guest_comment_cooldown_seconds" :min="0" :max="600" />
              <span class="form-help">秒，0 表示不限制</span>
            </el-form-item>
            <el-form-item label="重复内容拦截窗口">
              <el-input-number v-model="contentForm.guest_comment_duplicate_window_minutes" :min="0" :max="1440" />
              <span class="form-help">分钟，0 表示不限制相同内容重复提交</span>
            </el-form-item>
            <el-form-item label="敏感词处理">
              <el-select v-model="contentForm.comment_sensitive_action">
                <el-option label="命中后转审核" value="pending" />
                <el-option label="命中后拒绝" value="reject" />
              </el-select>
              <span class="form-help">对普通评论和划线评论都生效</span>
            </el-form-item>
            <el-form-item label="评论敏感词">
              <el-input
                v-model="contentForm.comment_sensitive_words"
                type="textarea"
                :rows="4"
                placeholder="每行一个，或用逗号分隔"
              />
            </el-form-item>
            <el-form-item label="启用划线评论">
              <el-switch v-model="contentForm.highlight_comment_enabled" />
            </el-form-item>
            <el-form-item label="每页文章数">
              <el-input-number v-model="contentForm.article_per_page" :min="5" :max="30" />
            </el-form-item>
            <el-form-item label="默认封面图">
              <el-input v-model="contentForm.default_cover_image" placeholder="默认封面图URL" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveContent" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="搜索设置" name="search">
        <el-card>
          <el-form :model="searchForm" label-width="140px">
            <el-form-item label="启用搜索">
              <el-switch v-model="searchForm.search_enabled" />
            </el-form-item>
            <el-form-item label="启用搜索建议">
              <el-switch v-model="searchForm.search_suggestion_enabled" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveSearch" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="邮箱设置" name="email">
        <el-card>
          <el-form :model="emailForm" label-width="140px">
            <el-form-item label="SMTP服务器">
              <el-input v-model="emailForm.smtp_host" placeholder="smtp.example.com" />
            </el-form-item>
            <el-form-item label="SMTP端口">
              <el-input v-model="emailForm.smtp_port" placeholder="587" />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="emailForm.smtp_username" placeholder="SMTP用户名" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="emailForm.smtp_password" type="password" placeholder="SMTP密码" show-password />
            </el-form-item>
            <el-form-item label="发件人邮箱">
              <el-input v-model="emailForm.smtp_from_email" placeholder="noreply@example.com" />
            </el-form-item>
            <el-form-item label="发件人名称">
              <el-input v-model="emailForm.smtp_from_name" placeholder="CSHub" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveEmail" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="所有设置" name="all">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>所有设置项</span>
              <el-button type="primary" @click="loadAllSettings" :loading="loading">刷新</el-button>
            </div>
          </template>
          <el-table :data="allSettings" style="width: 100%">
            <el-table-column prop="key" label="键" width="200" />
            <el-table-column prop="value" label="值" />
            <el-table-column prop="category" label="分类" width="120" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button type="primary" link @click="editSetting(row)">编辑</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <el-dialog v-model="showSettingDialog" title="编辑设置" width="500px">
          <el-form :model="settingForm" label-width="80px">
            <el-form-item label="键">
              <el-input v-model="settingForm.key" disabled />
            </el-form-item>
            <el-form-item label="值">
              <el-input v-model="settingForm.value" type="textarea" :rows="3" />
            </el-form-item>
          </el-form>
          <template #footer>
            <el-button @click="showSettingDialog = false">取消</el-button>
            <el-button type="primary" @click="saveSetting" :loading="saving">保存</el-button>
          </template>
        </el-dialog>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { adminAPI, settingAPI } from '@/api'
import { ElMessage } from 'element-plus'

const activeTab = ref('general')
const saving = ref(false)
const loading = ref(false)

const generalForm = reactive({
  site_name: '',
  site_description: '',
  site_keywords: '',
  site_logo: '',
  site_favicon: '',
  site_copyright: ''
})

const userForm = reactive({
  registration_enabled: true,
  email_verification_required: false,
  email_verification_retention_days: 30,
  default_user_role: 'user',
  password_min_length: 6
})

const contentForm = reactive({
  comment_enabled: true,
  comment_moderation: false,
  comment_need_login: false,
  guest_comment_captcha_enabled: true,
  guest_comment_email_verification_enabled: false,
  guest_comment_email_resend_cooldown_seconds: 60,
  guest_comment_email_verification_retention_days: 30,
  guest_comment_cooldown_seconds: 30,
  guest_comment_duplicate_window_minutes: 10,
  comment_sensitive_action: 'pending',
  comment_sensitive_words: '',
  highlight_comment_enabled: true,
  article_per_page: 10,
  default_cover_image: ''
})

const searchForm = reactive({
  search_enabled: true,
  search_suggestion_enabled: true
})

const emailForm = reactive({
  smtp_host: '',
  smtp_port: '587',
  smtp_username: '',
  smtp_password: '',
  smtp_from_email: '',
  smtp_from_name: 'CSHub'
})

const allSettings = ref([])
const showSettingDialog = ref(false)
const settingForm = reactive({
  key: '',
  value: ''
})

onMounted(() => {
  loadSettings()
})

const buildSettingMap = (settings) => (settings || []).reduce((map, item) => {
  map[item.key] = item.value
  return map
}, {})

const loadSettings = async () => {
  try {
    const siteInfo = await settingAPI.getSiteInfo()
    Object.assign(generalForm, siteInfo)
  } catch (e) {
    console.error('Failed to load site info:', e)
  }

  try {
    const userSettings = await settingAPI.getUserSettings()
    Object.assign(userForm, {
      registration_enabled: userSettings.registration_enabled ?? true,
      email_verification_required: userSettings.email_verification_required ?? false,
      email_verification_retention_days: Number(userSettings.email_verification_retention_days) >= 0 ? Number(userSettings.email_verification_retention_days) : 30,
      default_user_role: userSettings.default_user_role ?? 'user',
      password_min_length: parseInt(userSettings.password_min_length) || 6
    })
  } catch (e) {
    console.error('Failed to load user settings:', e)
  }

  try {
    const contentSettings = await settingAPI.getContentSettings()
    Object.assign(contentForm, {
      comment_enabled: contentSettings.comment_enabled !== 'false',
      comment_moderation: contentSettings.comment_moderation === 'true',
      comment_need_login: contentSettings.comment_need_login === 'true',
      guest_comment_captcha_enabled: contentSettings.guest_comment_captcha_enabled !== 'false',
      guest_comment_email_verification_enabled: contentSettings.guest_comment_email_verification_enabled === 'true',
      guest_comment_email_resend_cooldown_seconds: Number(contentSettings.guest_comment_email_resend_cooldown_seconds) >= 0 ? Number(contentSettings.guest_comment_email_resend_cooldown_seconds) : 60,
      guest_comment_email_verification_retention_days: Number(contentSettings.guest_comment_email_verification_retention_days) >= 0 ? Number(contentSettings.guest_comment_email_verification_retention_days) : 30,
      guest_comment_cooldown_seconds: Number(contentSettings.guest_comment_cooldown_seconds) >= 0 ? Number(contentSettings.guest_comment_cooldown_seconds) : 30,
      guest_comment_duplicate_window_minutes: Number(contentSettings.guest_comment_duplicate_window_minutes) >= 0 ? Number(contentSettings.guest_comment_duplicate_window_minutes) : 10,
      highlight_comment_enabled: contentSettings.highlight_comment_enabled !== 'false',
      article_per_page: contentSettings.article_per_page || 10,
      default_cover_image: contentSettings.default_cover_image || ''
    })
  } catch (e) {
    console.error('Failed to load content settings:', e)
  }

  try {
    const [settingsList, smtpSettings] = await Promise.all([
      adminAPI.getSettings(),
      adminAPI.getEmailSettings()
    ])
    const searchSettings = buildSettingMap(settingsList)
    Object.assign(contentForm, {
      comment_sensitive_action: searchSettings.comment_sensitive_action === 'reject' ? 'reject' : 'pending',
      comment_sensitive_words: searchSettings.comment_sensitive_words || ''
    })
    Object.assign(searchForm, {
      search_enabled: searchSettings.search_enabled !== 'false',
      search_suggestion_enabled: searchSettings.search_suggestion_enabled !== 'false'
    })
    Object.assign(emailForm, {
      smtp_host: smtpSettings.smtp_host || '',
      smtp_port: smtpSettings.smtp_port || '587',
      smtp_username: smtpSettings.smtp_username || '',
      smtp_password: smtpSettings.smtp_password || '',
      smtp_from_email: smtpSettings.smtp_from_email || '',
      smtp_from_name: smtpSettings.smtp_from_name || 'CSHub'
    })
    allSettings.value = settingsList || []
  } catch (e) {
    console.error('Failed to load admin settings:', e)
  }
}

const saveGeneral = async () => {
  saving.value = true
  try {
    await adminAPI.setSettings({
      site_name: generalForm.site_name,
      site_description: generalForm.site_description,
      site_keywords: generalForm.site_keywords,
      site_logo: generalForm.site_logo,
      site_favicon: generalForm.site_favicon,
      site_copyright: generalForm.site_copyright
    })
    ElMessage.success('保存成功')
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const saveUser = async () => {
  saving.value = true
  try {
    await adminAPI.setSettings({
      registration_enabled: String(userForm.registration_enabled),
      email_verification_required: String(userForm.email_verification_required),
      email_verification_retention_days: String(userForm.email_verification_retention_days),
      default_user_role: userForm.default_user_role,
      password_min_length: String(userForm.password_min_length)
    })
    ElMessage.success('保存成功')
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const saveContent = async () => {
  saving.value = true
  try {
    await adminAPI.setSettings({
      comment_enabled: String(contentForm.comment_enabled),
      comment_moderation: String(contentForm.comment_moderation),
      comment_need_login: String(contentForm.comment_need_login),
      guest_comment_captcha_enabled: String(contentForm.guest_comment_captcha_enabled),
      guest_comment_email_verification_enabled: String(contentForm.guest_comment_email_verification_enabled),
      guest_comment_email_resend_cooldown_seconds: String(contentForm.guest_comment_email_resend_cooldown_seconds),
      guest_comment_email_verification_retention_days: String(contentForm.guest_comment_email_verification_retention_days),
      guest_comment_cooldown_seconds: String(contentForm.guest_comment_cooldown_seconds),
      guest_comment_duplicate_window_minutes: String(contentForm.guest_comment_duplicate_window_minutes),
      comment_sensitive_action: contentForm.comment_sensitive_action,
      comment_sensitive_words: contentForm.comment_sensitive_words,
      highlight_comment_enabled: String(contentForm.highlight_comment_enabled),
      article_per_page: String(contentForm.article_per_page),
      default_cover_image: contentForm.default_cover_image
    })
    ElMessage.success('保存成功')
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const saveSearch = async () => {
  saving.value = true
  try {
    await adminAPI.setSettings({
      search_enabled: String(searchForm.search_enabled),
      search_suggestion_enabled: String(searchForm.search_suggestion_enabled)
    })
    ElMessage.success('保存成功')
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const saveEmail = async () => {
  saving.value = true
  try {
    await adminAPI.setSettings({
      smtp_host: emailForm.smtp_host,
      smtp_port: emailForm.smtp_port,
      smtp_username: emailForm.smtp_username,
      smtp_password: emailForm.smtp_password,
      smtp_from_email: emailForm.smtp_from_email,
      smtp_from_name: emailForm.smtp_from_name
    })
    ElMessage.success('保存成功')
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const loadAllSettings = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getSettings()
    allSettings.value = res || []
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const editSetting = (row) => {
  Object.assign(settingForm, {
    key: row.key,
    value: row.value
  })
  showSettingDialog.value = true
}

const saveSetting = async () => {
  saving.value = true
  try {
    await adminAPI.setSetting({
      key: settingForm.key,
      value: settingForm.value
    })
    ElMessage.success('保存成功')
    showSettingDialog.value = false
    loadAllSettings()
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.settings-page {
  padding: 20px;
}

.form-help {
  margin-left: 12px;
  color: #999;
  font-size: 12px;
}

.preview-img {
  margin-top: 8px;
  max-height: 60px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
