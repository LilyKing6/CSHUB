<template>
  <div class="guest-comment-fields">
    <el-input
      v-if="showName"
      v-model="name"
      class="guest-name-input"
      placeholder="你的称呼"
    />
    <el-input
      v-if="showEmail"
      v-model="email"
      class="guest-email-input"
      placeholder="你的邮箱"
    />
    <div v-if="showCaptcha" class="guest-captcha">
      <span class="guest-captcha-question">{{ captchaQuestion || '正在生成验证码...' }}</span>
      <el-input
        v-model="captchaAnswer"
        class="guest-captcha-input"
        placeholder="请输入答案"
        :disabled="captchaLoading"
      />
      <el-button text @click="$emit('refreshCaptcha')" :loading="captchaLoading">换一题</el-button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  showName: Boolean,
  showEmail: Boolean,
  showCaptcha: Boolean,
  name: String,
  email: String,
  captchaQuestion: String,
  captchaAnswer: String,
  captchaLoading: Boolean
})

const emit = defineEmits(['update:name', 'update:email', 'update:captchaAnswer', 'refreshCaptcha'])

const name = computed({
  get: () => props.name,
  set: (val) => emit('update:name', val)
})
const email = computed({
  get: () => props.email,
  set: (val) => emit('update:email', val)
})
const captchaAnswer = computed({
  get: () => props.captchaAnswer,
  set: (val) => emit('update:captchaAnswer', val)
})
</script>

<style scoped>
.guest-name-input {
  margin-bottom: 12px;
}

.guest-email-input {
  margin-bottom: 12px;
}

.guest-captcha {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.guest-captcha-question {
  color: #666;
  font-size: 14px;
}

.guest-captcha-input {
  max-width: 220px;
}
</style>
