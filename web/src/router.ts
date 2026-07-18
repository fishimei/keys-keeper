import { createRouter, createWebHistory } from 'vue-router'
import { api } from './api'
import Login from './views/Login.vue'
import Home from './views/Home.vue'
import Take from './views/Take.vue'
import Import from './views/Import.vue'
import Settings from './views/Settings.vue'
import Report from './views/Report.vue'
import Logs from './views/Logs.vue'
import TakeResult from './views/TakeResult.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login, meta: { public: true } },
    { path: '/', component: Home },
    { path: '/take', component: Take },
    { path: '/take/result', component: TakeResult },
    { path: '/import', component: Import },
    { path: '/logs', component: Logs },
    { path: '/settings', component: Settings },
    { path: '/report', component: Report },
  ],
})

let authChecked = false
let loggedIn = false

export function setLoggedIn(v: boolean) {
  loggedIn = v
  authChecked = true
}

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  if (!authChecked) {
    try {
      const me = await api.me()
      loggedIn = me.loggedIn
    } catch {
      loggedIn = false
    }
    authChecked = true
  }
  if (!loggedIn) return { path: '/login', query: { redirect: to.fullPath } }
  return true
})
