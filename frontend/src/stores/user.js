import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authAPI, settingAPI } from '@/api'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref(JSON.parse(localStorage.getItem('user') || '{}'))
  const siteInfo = ref({})
  const userSettings = ref({})
  const contentSettings = ref({})
  const searchSettings = ref({})

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  async function login(credentials) {
    const res = await authAPI.login(credentials)
    token.value = res.token
    user.value = res.user
    localStorage.setItem('token', res.token)
    localStorage.setItem('user', JSON.stringify(res.user))
    return res
  }

  async function register(data) {
    return await authAPI.register(data)
  }

  async function fetchProfile() {
    const res = await authAPI.getProfile()
    user.value = res
    localStorage.setItem('user', JSON.stringify(res))
    return res
  }

  async function updateProfile(data) {
    const res = await authAPI.updateProfile(data)
    await fetchProfile()
    return res
  }

  async function cancelPendingEmailChange() {
    const res = await authAPI.cancelPendingEmailChange()
    await fetchProfile()
    return res
  }

  async function changePassword(data) {
    return await authAPI.changePassword(data)
  }

  async function requestPasswordReset(email) {
    return await authAPI.requestPasswordReset({ email })
  }

  async function resendEmailVerification(email) {
    return await authAPI.resendEmailVerification({ email })
  }

  async function confirmEmailVerification(token) {
    return await authAPI.confirmEmailVerification({ token })
  }

  async function resetPassword(data) {
    return await authAPI.resetPassword(data)
  }

  function logout() {
    token.value = ''
    user.value = {}
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  async function fetchSiteInfo() {
    const res = await settingAPI.getSiteInfo()
    siteInfo.value = res
    return res
  }

  async function fetchUserSettings() {
    const res = await settingAPI.getUserSettings()
    userSettings.value = res
    return res
  }

  async function fetchContentSettings() {
    const res = await settingAPI.getContentSettings()
    contentSettings.value = res
    return res
  }

  async function fetchSearchSettings() {
    const res = await settingAPI.getSearchSettings()
    searchSettings.value = res
    return res
  }

  return {
    token,
    user,
    siteInfo,
    userSettings,
    contentSettings,
    searchSettings,
    isLoggedIn,
    isAdmin,
    login,
    register,
    fetchProfile,
    updateProfile,
    cancelPendingEmailChange,
    changePassword,
    requestPasswordReset,
    resendEmailVerification,
    confirmEmailVerification,
    resetPassword,
    logout,
    fetchSiteInfo,
    fetchUserSettings,
    fetchContentSettings,
    fetchSearchSettings
  }
})
