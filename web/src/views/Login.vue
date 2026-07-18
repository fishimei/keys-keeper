<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { setLoggedIn } from '../router'

const password = ref('')
const err = ref('')
const loading = ref(false)
const router = useRouter()
const route = useRoute()

async function submit() {
  err.value = ''
  loading.value = true
  try {
    await api.login(password.value)
    setLoggedIn(true)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    router.replace(redirect || '/')
  } catch (e: any) {
    err.value = e.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <form class="panel" @submit.prevent="submit">
      <div class="kicker">sign in</div>
      <h1 class="h1">Keys Keeper</h1>
      <div class="field" style="margin-top: 1.4rem">
        <label>Password</label>
        <input
          v-model="password"
          class="input"
          type="password"
          autocomplete="current-password"
          autofocus
        />
      </div>
      <p v-if="err" class="err">{{ err }}</p>
      <button class="btn btn-block" type="submit" :disabled="loading || !password">
        {{ loading ? '…' : '进入' }}
      </button>
    </form>
  </div>
</template>

<style scoped>
.login {
  position: relative;
  z-index: 1;
  min-height: 100dvh;
  display: grid;
  place-items: center;
  padding: 1.5rem;
}
.panel {
  width: 100%;
  max-width: 22rem;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  padding: 1.5rem 1.35rem 1.4rem;
}
.btn-block {
  margin-top: 0.4rem;
}
</style>
