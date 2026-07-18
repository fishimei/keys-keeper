<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, type Platform } from '../api'

const platforms = ref<Platform[]>([])
const err = ref('')
const loading = ref(true)
const showCreate = ref(false)
const name = ref('')
const note = ref('')
const creating = ref(false)
const router = useRouter()

async function load() {
  loading.value = true
  err.value = ''
  try {
    platforms.value = await api.platforms()
  } catch (e: any) {
    err.value = e.message
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!name.value.trim()) return
  creating.value = true
  try {
    await api.createPlatform({ name: name.value.trim(), note: note.value.trim() })
    name.value = ''
    note.value = ''
    showCreate.value = false
    await load()
  } catch (e: any) {
    err.value = e.message
  } finally {
    creating.value = false
  }
}

function goTake(p: Platform) {
  router.push({ path: '/take', query: { platformId: String(p.id) } })
}
function goImport(p: Platform) {
  router.push({ path: '/import', query: { platformId: String(p.id) } })
}

onMounted(load)
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div>
        <div class="kicker">inventory</div>
        <h1 class="h1">库存</h1>
      </div>
      <button class="btn" @click="showCreate = !showCreate">新建</button>
    </div>

    <div v-if="showCreate" class="card create">
      <div class="field">
        <label>Name</label>
        <input v-model="name" class="input" />
      </div>
      <div class="field">
        <label>Note</label>
        <input v-model="note" class="input" />
      </div>
      <button class="btn" :disabled="creating || !name.trim()" @click="create">
        {{ creating ? '…' : '创建' }}
      </button>
    </div>

    <p v-if="err" class="err">{{ err }}</p>
    <p v-if="loading" class="muted">…</p>

    <div v-else-if="!platforms.length" class="empty card">
      <button class="btn" @click="showCreate = true">新建平台</button>
    </div>

    <div v-else class="grid">
      <article v-for="p in platforms" :key="p.id" class="card plat">
        <div class="row-between">
          <div>
            <div class="name">{{ p.name }}</div>
            <div v-if="p.note" class="note">{{ p.note }}</div>
          </div>
          <span class="chip" :class="{ warn: p.available <= 5 }">taken {{ p.taken }}</span>
        </div>
        <div class="num-xl">{{ p.available }}</div>
        <div class="meta">total {{ p.total }}</div>
        <div class="actions">
          <button class="btn" @click="goTake(p)">取出</button>
          <button class="btn" @click="goImport(p)">入库</button>
        </div>
      </article>
    </div>
  </div>
</template>

<style scoped>
.create {
  margin-bottom: 1rem;
}
.create .btn {
  margin-top: 0.2rem;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
  gap: 0.85rem;
}
.plat {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  transition: border-color 160ms ease, transform 160ms ease;
}
.plat:hover {
  border-color: color-mix(in srgb, var(--accent) 35%, var(--line));
}
.name {
  font-family: var(--serif);
  font-size: 1.05rem;
  font-weight: 500;
}
.note,
.meta {
  color: var(--muted);
  font-size: 0.78rem;
}
.meta {
  margin-bottom: 0.55rem;
  font-family: var(--mono);
  letter-spacing: 0.02em;
}
.actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.5rem;
  margin-top: auto;
}
.empty {
  display: grid;
  place-items: center;
  min-height: 8rem;
}
</style>
