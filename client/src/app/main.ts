import './styles/main.css'

import { createApp } from 'vue'
import App from './app.vue'
import router from './routes'

async function enableMocking() {
  if (!import.meta.env.DEV) return
  const { worker } = await import('@/shared/api/mock/browser')
  await worker.start({ onUnhandledFrame: 'bypass' })
}

await enableMocking()

const app = createApp(App)

app.use(router)

app.mount('#app')
