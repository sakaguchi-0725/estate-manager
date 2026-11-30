import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

async function enableMocking() {
  if (!import.meta.env.DEV) return
  const { worker } = await import('./mocks/browser')
  await worker.start({ onUnhandledFrame: 'bypass' })
}

await enableMocking()

const app = createApp(App)

app.use(router)

app.mount('#app')
