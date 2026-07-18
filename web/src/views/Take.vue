<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type Platform } from '../api'

const platforms = ref<Platform[]>([])
const platformId = ref<number | null>(null)
const count = ref(1)
const format = ref<'lines' | 'csv' | 'json'>('lines')
const err = ref('')
const loading = ref(false)
const route = useRoute()
const router = useRouter()

const selected = computed(() => platforms.value.find((p) => p.id === platformId.value) || null)
const maxCount = computed(() => selected.value?.available ?? 0)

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
  if (!platformId.value || count.value <= 0) return
  err.value = ''
  loading.value = true
  try {
    const res = await api.take(platformId.value, count.value, format.value)
    sessionStorage.setItem('kk_last_take', JSON.stringify(res))
    router.push('/take/result')
  } catch (e: any) {
    err.value = e.message || '取出失败'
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
        <div class="kicker">consume</div>
        <h1 class="h1">取出</h1>
      </div>
    </div>

    <div class="card form">
      <div class="field">
        <label>Platform</label>
        <select v-model.number="platformId" class="select">
          <option v-for="p in platforms" :key="p.id" :value="p.id">
            {{ p.name }} · {{ p.available }}
          </option>
        </select>
      </div>

      <div class="field">
        <label>Count</label>
        <input
          v-model.number="count"
          class="input count"
          type="number"
          min="1"
          :max="maxCount || undefined"
          inputmode="numeric"
        />
      </div>

      <div class="field">
        <label>Format</label>
        <div class="seg">
          <button type="button" class="btn" :class="{ on: format === 'lines' }" @click="format = 'lines'">
            lines
          </button>
          <button type="button" class="btn" :class="{ on: format === 'csv' }" @click="format = 'csv'">
            csv
          </button>
          <button type="button" class="btn" :class="{ on: format === 'json' }" @click="format = 'json'">
            json
          </button>
        </div>
      </div>

      <p v-if="err" class="err">{{ err }}</p>

      <button
        class="btn action"
        :disabled="loading || !platformId || count < 1 || count > maxCount || maxCount === 0"
        @click="submit"
      >
        {{ loading ? '…' : '取出' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.form {
  max-width: 28rem;
}
.count {
  font-family: var(--serif);
  font-size: 1.6rem;
  font-weight: 500;
  max-width: 10rem;
}
.action {
  margin-top: 0.35rem;
  min-width: 7rem;
}
</style>
