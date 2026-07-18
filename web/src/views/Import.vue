<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api, type ImportResult, type Platform } from '../api'

const platforms = ref<Platform[]>([])
const platformId = ref<number | null>(null)
const text = ref('')
const err = ref('')
const result = ref<ImportResult | null>(null)
const loading = ref(false)
const route = useRoute()

const lineCount = computed(() =>
  text.value
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean).length,
)

async function load() {
  platforms.value = await api.platforms()
  const q = Number(route.query.platformId)
  if (q && platforms.value.some((p) => p.id === q)) {
    platformId.value = q
  } else if (platforms.value.length) {
    platformId.value = platforms.value[0].id
  }
}

async function submit() {
  if (!platformId.value || !lineCount.value) return
  err.value = ''
  result.value = null
  loading.value = true
  try {
    result.value = await api.importKeys(platformId.value, text.value)
    text.value = ''
    platforms.value = await api.platforms()
  } catch (e: any) {
    err.value = e.message || '导入失败'
  } finally {
    loading.value = false
  }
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
        <div class="kicker">import</div>
        <h1 class="h1">入库</h1>
      </div>
      <span v-if="lineCount" class="chip">{{ lineCount }} lines</span>
    </div>

    <div class="field">
      <label>Platform</label>
      <select v-model.number="platformId" class="select" style="max-width: 22rem">
        <option v-for="p in platforms" :key="p.id" :value="p.id">{{ p.name }}</option>
      </select>
    </div>

    <div class="terminal">
      <div class="terminal-bar">
        <span class="dot" />
        <span class="dot" />
        <span class="dot" />
        <span class="title">paste keys</span>
      </div>
      <textarea v-model="text" class="textarea body" rows="14" />
    </div>

    <p v-if="err" class="err">{{ err }}</p>
    <p v-if="result" class="ok-msg">
      +{{ result.added }}
      <span v-if="result.skippedDuplicate" class="muted"> · dup {{ result.skippedDuplicate }}</span>
    </p>

    <button
      class="btn action"
      :disabled="loading || !platformId || !lineCount"
      @click="submit"
    >
      {{ loading ? '…' : '导入' }}
    </button>
  </div>
</template>

<style scoped>
.terminal {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  overflow: hidden;
  background: var(--panel);
  margin-bottom: 0.25rem;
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
  min-height: 18rem;
  background: transparent;
  box-shadow: none;
}
.body:focus {
  box-shadow: none;
  border: none;
  background: color-mix(in srgb, var(--panel-soft) 50%, transparent);
}
.action {
  margin-top: 0.85rem;
  min-width: 7rem;
}
</style>
