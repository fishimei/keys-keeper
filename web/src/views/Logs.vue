<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type TakeBatch } from '../api'

const list = ref<TakeBatch[]>([])
const detail = ref<TakeBatch | null>(null)
const err = ref('')
const loading = ref(true)

async function load() {
  loading.value = true
  err.value = ''
  try {
    list.value = await api.batches(80)
  } catch (e: any) {
    err.value = e.message
  } finally {
    loading.value = false
  }
}

async function open(id: number) {
  err.value = ''
  try {
    detail.value = await api.batch(id)
  } catch (e: any) {
    err.value = e.message
  }
}

function fmtTime(s: string) {
  try {
    return new Date(s).toLocaleString()
  } catch {
    return s
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div>
        <div class="kicker">history</div>
        <h1 class="h1">日志</h1>
      </div>
    </div>

    <p v-if="err" class="err">{{ err }}</p>
    <p v-if="loading" class="muted">…</p>

    <div v-else-if="!list.length" class="muted">—</div>

    <div v-else class="layout">
      <div class="list">
        <button
          v-for="b in list"
          :key="b.id"
          type="button"
          class="row-item"
          :class="{ on: detail?.id === b.id }"
          @click="open(b.id)"
        >
          <div class="row-between">
            <span class="name">{{ b.platformName || ('#' + b.platformId) }}</span>
            <span class="chip">#{{ b.id }}</span>
          </div>
          <div class="meta">
            {{ b.count }} · {{ b.via }} · {{ b.format }}
          </div>
          <div class="meta">{{ fmtTime(b.createdAt) }}</div>
        </button>
      </div>

      <div v-if="detail" class="detail card">
        <div class="row-between">
          <div>
            <div class="name">{{ detail.platformName }}</div>
            <div class="meta">#{{ detail.id }} · {{ detail.count }} · {{ detail.via }}</div>
          </div>
          <button class="btn" type="button" @click="detail = null">关闭</button>
        </div>
        <div class="keys">
          <div v-for="(k, i) in detail.keysMasked || []" :key="i" class="keyline">{{ k }}</div>
          <div v-if="!detail.keysMasked?.length" class="muted">—</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
  gap: 0.9rem;
  align-items: start;
}
.list {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  max-height: 70vh;
  overflow: auto;
}
.row-item {
  text-align: left;
  width: 100%;
  padding: 0.7rem 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--text);
}
.row-item.on {
  border-color: color-mix(in srgb, var(--accent) 40%, var(--line));
  background: var(--accent-soft);
}
.name {
  font-family: var(--serif);
  font-weight: 500;
}
.meta {
  margin-top: 0.2rem;
  font-family: var(--mono);
  font-size: 0.72rem;
  color: var(--muted);
}
.detail {
  position: sticky;
  top: 0.5rem;
}
.keys {
  margin-top: 0.85rem;
  border-top: 1px solid var(--line);
  padding-top: 0.7rem;
  font-family: var(--mono);
  font-size: 0.82rem;
  line-height: 1.55;
  max-height: 55vh;
  overflow: auto;
}
.keyline {
  padding: 0.15rem 0;
  border-bottom: 1px solid color-mix(in srgb, var(--line) 70%, transparent);
  word-break: break-all;
}
.keyline:last-child {
  border-bottom: none;
}
@media (max-width: 760px) {
  .layout {
    grid-template-columns: 1fr;
  }
  .detail {
    position: static;
  }
}
</style>
