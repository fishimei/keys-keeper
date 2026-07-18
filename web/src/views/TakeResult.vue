<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { copyText, type TakeResult } from '../api'

const data = ref<TakeResult | null>(null)
const msg = ref('')
const router = useRouter()

onMounted(() => {
  const raw = sessionStorage.getItem('kk_last_take')
  if (!raw) {
    router.replace('/take')
    return
  }
  try {
    data.value = JSON.parse(raw)
  } catch {
    router.replace('/take')
  }
})

async function copy() {
  if (!data.value) return
  const ok = await copyText(data.value.text)
  msg.value = ok ? '已复制' : '复制失败'
}

function done() {
  sessionStorage.removeItem('kk_last_take')
  router.replace('/')
}
</script>

<template>
  <div class="page" v-if="data">
    <div class="page-head">
      <div>
        <div class="kicker">batch {{ data.batchId }}</div>
        <h1 class="h1">{{ data.count }} keys</h1>
      </div>
    </div>

    <div class="terminal">
      <div class="terminal-bar">
        <span class="dot" />
        <span class="dot" />
        <span class="dot" />
        <span class="title">{{ data.format }}</span>
      </div>
      <textarea
        class="textarea body"
        readonly
        :value="data.text"
        @focus="($event.target as HTMLTextAreaElement).select()"
      />
    </div>

    <p v-if="msg" class="ok-msg">{{ msg }}</p>

    <div class="actions">
      <button class="btn" @click="copy">复制</button>
      <button class="btn" @click="router.replace('/take')">继续</button>
      <button class="btn" @click="done">完成</button>
    </div>
  </div>
</template>

<style scoped>
.terminal {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  overflow: hidden;
  background: var(--panel);
}
.terminal-bar {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.55rem 0.75rem;
  border-bottom: 1px solid var(--line);
  background: color-mix(in srgb, var(--panel-soft) 80%, var(--panel));
}
.dot {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 50%;
  background: color-mix(in srgb, var(--muted) 45%, transparent);
}
.title {
  margin-left: 0.4rem;
  font-family: var(--mono);
  font-size: 0.72rem;
  color: var(--muted);
  letter-spacing: 0.06em;
  text-transform: uppercase;
}
.body {
  border: none;
  border-radius: 0;
  min-height: 16rem;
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
  margin-top: 1rem;
  flex-wrap: wrap;
}
</style>
