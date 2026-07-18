<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const showNav = computed(() => route.path !== '/login')
const open = ref(true)

function isMobile() {
  return typeof window !== 'undefined' && window.innerWidth <= 860
}

function syncOpen() {
  open.value = !isMobile()
}

function onResize() {
  // only auto-open when crossing to desktop; keep user choice otherwise
  if (!isMobile()) open.value = true
}

onMounted(() => {
  syncOpen()
  window.addEventListener('resize', onResize)
})
onUnmounted(() => {
  window.removeEventListener('resize', onResize)
})

watch(
  () => route.path,
  () => {
    if (isMobile()) open.value = false
  },
)

function toggle() {
  open.value = !open.value
}
function closeIfMobile() {
  if (isMobile()) open.value = false
}
</script>

<template>
  <div v-if="!showNav" class="bare">
    <router-view />
  </div>
  <div v-else class="shell" :class="{ 'side-closed': !open, 'is-mobile': true }">
    <div v-if="open" class="backdrop" @click="open = false" />

    <aside class="side" :class="{ open }">
      <div class="side-head">
        <div>
          <div class="brand-kicker">vault</div>
          <div class="brand">Keys Keeper</div>
        </div>
        <button class="icon-btn" type="button" @click="toggle" aria-label="关闭">×</button>
      </div>

      <nav class="docs-nav">
        <div class="docs-nav-section">
          <div class="docs-nav-heading">Inventory</div>
          <router-link to="/" custom v-slot="{ href, navigate, isExactActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isExactActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >库存</a
            >
          </router-link>
          <router-link to="/take" custom v-slot="{ href, navigate, isActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >取出</a
            >
          </router-link>
          <router-link to="/import" custom v-slot="{ href, navigate, isActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >入库</a
            >
          </router-link>
        </div>
        <div class="docs-nav-section">
          <div class="docs-nav-heading">System</div>
          <router-link to="/logs" custom v-slot="{ href, navigate, isActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >日志</a
            >
          </router-link>
          <router-link to="/report" custom v-slot="{ href, navigate, isActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >报告</a
            >
          </router-link>
          <router-link to="/settings" custom v-slot="{ href, navigate, isActive }">
            <a
              :href="href"
              class="docs-nav-link"
              :class="{ 'is-active': isActive }"
              @click="
                navigate($event);
                closeIfMobile();
              "
              >设置</a
            >
          </router-link>
        </div>
      </nav>
    </aside>

    <div class="content">
      <header class="topbar">
        <button class="icon-btn menu" type="button" @click="toggle">
          {{ open ? '收起' : '菜单' }}
        </button>
      </header>
      <main class="shell-main">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style scoped>
.bare {
  position: relative;
  z-index: 1;
}

.shell {
  position: relative;
  z-index: 1;
  min-height: 100dvh;
  display: grid;
  grid-template-columns: var(--side-w) minmax(0, 1fr);
}

.shell.side-closed {
  grid-template-columns: 0 minmax(0, 1fr);
}

.backdrop {
  display: none;
}

.side {
  position: sticky;
  top: 0;
  align-self: start;
  height: 100dvh;
  overflow: auto;
  padding: 1.2rem 0.85rem 1.5rem;
  padding-left: calc(0.85rem + var(--safe-l));
  background: color-mix(in srgb, var(--panel) 92%, transparent);
  border-right: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  gap: 1.4rem;
  transition: transform 180ms ease, opacity 180ms ease;
}

.shell.side-closed .side {
  opacity: 0;
  pointer-events: none;
  overflow: hidden;
}

.side-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.2rem 0.45rem 0.4rem;
}

.brand-kicker {
  font-family: var(--mono);
  font-size: 0.62rem;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--muted);
  margin-bottom: 0.2rem;
}

.brand {
  font-family: var(--serif);
  font-size: 1.05rem;
  font-weight: 500;
  color: var(--text);
  white-space: nowrap;
}

.docs-nav {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
}

.docs-nav-section {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.docs-nav-heading {
  font-family: var(--mono);
  font-size: 0.62rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--muted);
  padding: 0.15rem 0.55rem 0.4rem;
}

.docs-nav-link {
  display: flex;
  align-items: center;
  min-height: 1.85rem;
  padding: 0.28rem 0.55rem;
  border-radius: 7px;
  font-size: 0.92rem;
  color: var(--muted);
  border-left: 3px solid transparent;
  transition:
    background 140ms ease,
    color 140ms ease,
    border-color 140ms ease;
}

.docs-nav-link:hover {
  color: var(--text);
  background: var(--accent-softer);
}

.docs-nav-link.is-active {
  color: var(--text);
  background: var(--accent-soft);
  border-left-color: var(--accent);
  font-weight: 600;
}

.content {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.topbar {
  display: flex;
  align-items: center;
  min-height: 2.75rem;
  padding: 0.55rem 1.1rem 0;
  background: transparent;
}

.icon-btn {
  min-height: 2.1rem;
  padding: 0 0.7rem;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--panel);
  font-size: 0.82rem;
  color: var(--copy);
}

.side .icon-btn {
  width: 2rem;
  min-height: 2rem;
  padding: 0;
  font-size: 1.15rem;
  line-height: 1;
  color: var(--muted);
}

@media (max-width: 860px) {
  .shell {
    grid-template-columns: 1fr;
  }

  .shell.side-closed {
    grid-template-columns: 1fr;
  }

  .side {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    z-index: 40;
    width: min(78vw, 16rem);
    height: 100dvh;
    transform: translateX(-105%);
    opacity: 1;
    pointer-events: auto;
    box-shadow: none;
  }

  .side.open {
    transform: translateX(0);
  }

  .shell.side-closed .side {
    opacity: 1;
    pointer-events: auto;
    transform: translateX(-105%);
  }

  .backdrop {
    display: block;
    position: fixed;
    inset: 0;
    background: color-mix(in srgb, var(--color-evening-blue) 28%, transparent);
    z-index: 30;
  }

  .topbar {
    position: sticky;
    top: 0;
    z-index: 20;
    padding: 0.55rem 0.85rem;
    border-bottom: 1px solid var(--line);
    background: color-mix(in srgb, var(--bg-canvas) 88%, transparent);
    backdrop-filter: blur(8px);
  }
}
</style>
