import { createPinia } from 'pinia'
import { createApp } from 'vue'

import App from './App.vue'
import router from './router'
import './style.css'

// Restore persisted theme before mounting to avoid a flash.
try {
  const saved = localStorage.getItem('mediahub:theme')
  if (saved === 'light' || saved === 'dark') document.documentElement.dataset.theme = saved
} catch {
  /* ignore */
}

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')

if (window.self !== window.top) {
  document.documentElement.classList.add('is-embedded')
}
