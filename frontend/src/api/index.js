import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 15000
})

api.interceptors.request.use(
  config => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

api.interceptors.response.use(
  response => {
    return response.data
  },
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error.response?.data || error)
  }
)

export const authAPI = {
  register: (data) => api.post('/auth/register', data),
  login: (data) => api.post('/auth/login', data),
  resendEmailVerification: (data) => api.post('/auth/email/verification/resend', data),
  confirmEmailVerification: (data) => api.post('/auth/email/verification/confirm', data),
  getProfile: () => api.get('/user/profile'),
  updateProfile: (data) => api.put('/user/profile', data),
  cancelPendingEmailChange: () => api.delete('/user/email/pending'),
  changePassword: (data) => api.put('/user/password', data),
  requestPasswordReset: (data) => api.post('/auth/password/reset', data),
  resetPassword: (data) => api.post('/auth/password/reset/confirm', data)
}

export const articleAPI = {
  getList: (params) => api.get('/articles', { params }),
  getFeatured: () => api.get('/articles/featured'),
  getBySlug: (slug) => api.get(`/articles/${slug}`),
  create: (data) => api.post('/articles', data),
  update: (id, data) => api.put(`/articles/${id}`, data),
  delete: (id) => api.delete(`/articles/${id}`)
}

export const categoryAPI = {
  getList: () => api.get('/categories'),
  getBySlug: (slug) => api.get(`/categories/${slug}`),
  create: (data) => api.post('/categories', data),
  update: (id, data) => api.put(`/categories/${id}`, data),
  delete: (id) => api.delete(`/categories/${id}`)
}

export const tagAPI = {
  getList: () => api.get('/tags'),
  getBySlug: (slug) => api.get(`/tags/${slug}`),
  create: (data) => api.post('/tags', data),
  update: (id, data) => api.put(`/tags/${id}`, data),
  delete: (id) => api.delete(`/tags/${id}`)
}

export const commentAPI = {
  getByArticle: (slug) => api.get(`/articles/${slug}/comments`),
  create: (data) => api.post('/comments', data),
  update: (id, data) => api.put(`/comments/${id}`, data),
  delete: (id) => api.delete(`/comments/${id}`)
}

export const highlightCommentAPI = {
  getByArticle: (slug) => api.get(`/articles/${slug}/highlight-comments`),
  create: (data) => api.post('/highlight-comments', data),
  update: (id, data) => api.put(`/highlight-comments/${id}`, data),
  delete: (id) => api.delete(`/highlight-comments/${id}`)
}

export const guestCommentCaptchaAPI = {
  get: () => api.get('/guest-comment-captcha')
}

export const guestCommentEmailVerificationAPI = {
  resend: (data) => api.post('/guest-comment/email/verification/resend', data),
  confirm: (data) => api.post('/guest-comment/email/verification/confirm', data)
}

export const searchAPI = {
  search: (params) => api.get('/search', { params }),
  suggestions: (params) => api.get('/search/suggestions', { params })
}

export const settingAPI = {
  getSiteInfo: () => api.get('/settings/site'),
  getUserSettings: () => api.get('/settings/user'),
  getContentSettings: () => api.get('/settings/content'),
  getSearchSettings: () => api.get('/settings/search')
}

export const uploadAPI = {
  uploadImage: (formData) => api.post('/upload/image', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

export const adminAPI = {
  getUsers: (params) => api.get('/admin/users', { params }),
  getEmailVerifications: (params) => api.get('/admin/email-verifications', { params }),
  cleanupEmailVerifications: () => api.post('/admin/email-verifications/cleanup'),
  resendEmailVerification: (data) => api.post('/admin/email/verification/resend', data),
  invalidatePendingEmailChange: (data) => api.post('/admin/email/verification/invalidate', data),
  deleteUser: (id) => api.delete(`/admin/users/${id}`),
  getArticles: (params) => api.get('/admin/articles', { params }),
  getArticle: (id) => api.get(`/admin/articles/${id}`),
  updateArticle: (id, data) => api.put(`/admin/articles/${id}`, data),
  deleteArticle: (id) => api.delete(`/admin/articles/${id}`),
  getCategories: () => api.get('/admin/categories'),
  createCategory: (data) => api.post('/admin/categories', data),
  updateCategory: (id, data) => api.put(`/admin/categories/${id}`, data),
  deleteCategory: (id) => api.delete(`/admin/categories/${id}`),
  getTags: () => api.get('/admin/tags'),
  createTag: (data) => api.post('/admin/tags', data),
  updateTag: (id, data) => api.put(`/admin/tags/${id}`, data),
  deleteTag: (id) => api.delete(`/admin/tags/${id}`),
  getComments: (params) => api.get('/admin/comments', { params }),
  updateComment: (id, data) => api.put(`/admin/comments/${id}`, data),
  deleteComment: (id) => api.delete(`/admin/comments/${id}`),
  getGuestCommentEmailVerifications: (params) => api.get('/admin/guest-comment/email-verifications', { params }),
  cleanupGuestCommentEmailVerifications: () => api.post('/admin/guest-comment/email-verifications/cleanup'),
  resendGuestCommentVerification: (data) => api.post('/admin/guest-comment/email/verification/resend', data),
  invalidateGuestCommentVerification: (data) => api.post('/admin/guest-comment/email/verification/invalidate', data),
  getHighlightComments: (params) => api.get('/admin/highlight-comments', { params }),
  updateHighlightComment: (id, data) => api.put(`/admin/highlight-comments/${id}`, data),
  deleteHighlightComment: (id) => api.delete(`/admin/highlight-comments/${id}`),
  getCommentsByArticle: (slug) => api.get(`/admin/articles/by-slug/${slug}/comments`),
  getHighlightCommentsByArticle: (slug) => api.get(`/admin/articles/by-slug/${slug}/highlight-comments`),
  getSettings: () => api.get('/admin/settings'),
  getEmailSettings: () => api.get('/admin/settings/email'),
  setSetting: (data) => api.post('/admin/settings', data),
  setSettings: (settings) => api.post('/admin/settings/batch', { settings })
}

export default api
