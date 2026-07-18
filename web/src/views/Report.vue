<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type Stats } from '../api'

const stats = ref<Stats | null>(null)
const err = ref('')

onMounted(async () => {
  try {
    stats.value = await api.stats()
  } catch (e: any) {
    err.value = e.message
  }
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div>
        <div class="kicker">report</div>
        <h1 class="h1">报告</h1>
      </div>
    </div>

    <p v-if="err" class="err">{{ err }}</p>
    <p v-else-if="!stats" class="muted">…</p>
    <template v-else>
      <div class="hero card">
        <div class="kicker" style="margin: 0">last 7 days</div>
        <div class="num-xl">{{ stats.takenLast7Days }}</div>
      </div>

      <div v-if="stats.lowStock.length" class="section">
        <div class="kicker">low stock ≤ {{ stats.lowStockThreshold }}</div>
        <div v-for="p in stats.lowStock" :key="p.id" class="line">
          <span>{{ p.name }}</span>
          <span class="chip warn">{{ p.available }}</span>
        </div>
      </div>

      <div class="section table">
        <div class="kicker">platforms</div>
        <div v-for="p in stats.platforms" :key="p.id" class="line">
          <div>
            <div class="name">{{ p.name }}</div>
            <div class="meta">taken {{ p.taken }} · total {{ p.total }}</div>
          </div>
          <div class="avail">{{ p.available }}</div>
        </div>
        <p v-if="!stats.platforms.length" class="muted">—</p>
      </div>
    </template>
  </div>
</template>

<style scoped>
.hero {
  margin-bottom: 1.1rem;
  max-width: 16rem;
}
.section {
  border-top: 1px solid var(--line);
  padding-top: 0.9rem;
  margin-top: 0.4rem;
  max-width: 34rem;
}
.line {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  padding: 0.7rem 0;
  border-bottom: 1px solid var(--line);
}
.line:last-child {
  border-bottom: none;
}
.name {
  font-family: var(--serif);
  font-weight: 500;
}
.meta {
  font-family: var(--mono);
  font-size: 0.72rem;
  color: var(--muted);
  margin-top: 0.15rem;
}
.avail {
  font-family: var(--serif);
  font-size: 1.35rem;
  font-weight: 500;
}
</style>
