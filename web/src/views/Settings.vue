<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, type APIKeyResult, type Me } from '../api'
import { setLoggedIn } from '../router'

const me = ref<Me | null>(null)
const err = ref('')
const msg = ref('')
const fresh = ref<APIKeyResult | null>(null)
const busy = ref(false)
const router = useRouter()

const currentPw = ref('')
const newPw = ref('')
const newPw2 = ref('')

async function load() {
  me.value = await api.me()
}

async function gen() {
  err.value = ''
  msg.value = ''
  busy.value = true
  try {
    fresh.value = await api.genAPIKey()
    me.value = await api.me()
    msg.value = '已生成'
  } catch (e: any) {
    err.value = e.message
  } finally {
    busy.value = false
  }
}

async function clearKey() {
  if (!confirm('清除 API Key？')) return
  busy.value = true
  err.value = ''
  try {
    await api.clearAPIKey()
    fresh.value = null
    me.value = await api.me()
    msg.value = '已清除'
  } catch (e: any) {
    err.value = e.message
  } finally {
    busy.value = false
  }
}

async function changePassword() {
  err.value = ''
  msg.value = ''
  if (!currentPw.value || !newPw.value) {
    err.value = '填写完整'
    return
  }
  if (newPw.value !== newPw2.value) {
    err.value = '两次新密码不一致'
    return
  }
  busy.value = true
  try {
    await api.changePassword(currentPw.value, newPw.value)
    setLoggedIn(false)
    router.replace('/login')
  } catch (e: any) {
    err.value = e.message
  } finally {
    busy.value = false
  }
}

async function logout() {
  await api.logout()
  setLoggedIn(false)
  router.replace('/login')
}

onMounted(async () => {
  try {
    await load()
  } catch (e: any) {
    err.value = e.message
  }
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div>
        <div class="kicker">settings</div>
        <h1 class="h1">设置</h1>
      </div>
    </div>

    <div class="card block">
      <div class="title">密码</div>
      <div class="field" style="margin-top: 0.8rem">
        <label>当前</label>
        <input v-model="currentPw" class="input" type="password" autocomplete="current-password" />
      </div>
      <div class="field">
        <label>新密码</label>
        <input v-model="newPw" class="input" type="password" autocomplete="new-password" />
      </div>
      <div class="field">
        <label>确认</label>
        <input v-model="newPw2" class="input" type="password" autocomplete="new-password" />
      </div>
      <button
        class="btn"
        :disabled="busy || !currentPw || !newPw || !newPw2"
        @click="changePassword"
      >
        修改并重新登录
      </button>
    </div>

    <div class="card block" style="margin-top: 0.9rem">
      <div class="row-between">
        <div class="title">API Key</div>
        <span class="chip" :class="{ ok: me?.apiKeyEnabled }">
          {{ me?.apiKeyEnabled ? me.apiKeyPrefix + '…' : 'off' }}
        </span>
      </div>

      <div v-if="fresh" class="terminal">
        <div class="terminal-bar">
          <span class="dot" />
          <span class="dot" />
          <span class="dot" />
          <span class="bar-title">once</span>
        </div>
        <textarea class="textarea body" readonly :value="fresh.key" />
      </div>

      <div class="actions">
        <button class="btn" :disabled="busy" @click="gen">
          {{ me?.apiKeyEnabled ? '轮换' : '生成' }}
        </button>
        <button class="btn" :disabled="busy || !me?.apiKeyEnabled" @click="clearKey">清除</button>
      </div>
    </div>

    <p v-if="msg" class="ok-msg">{{ msg }}</p>
    <p v-if="err" class="err">{{ err }}</p>

    <button class="btn logout" @click="logout">退出登录</button>
  </div>
</template>

<style scoped>
.block {
  max-width: 30rem;
}
.title {
  font-family: var(--serif);
  font-size: 1.05rem;
  font-weight: 500;
}
.terminal {
  margin-top: 0.9rem;
  border: 1px solid var(--line);
  border-radius: 8px;
  overflow: hidden;
  background: var(--panel-soft);
}
.terminal-bar {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.45rem 0.7rem;
  border-bottom: 1px solid var(--line);
}
.dot {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 50%;
  background: color-mix(in srgb, var(--muted) 45%, transparent);
}
.bar-title {
  margin-left: 0.35rem;
  font-family: var(--mono);
  font-size: 0.68rem;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted);
}
.body {
  border: none;
  border-radius: 0;
  min-height: 5.5rem;
  background: transparent;
  box-shadow: none;
}
.body:focus {
  box-shadow: none;
  border: none;
}
.actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.95rem;
}
.logout {
  margin-top: 1.1rem;
}
</style>
