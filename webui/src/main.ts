import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { useAuth } from './composables/useAuth'
import './style.css'

void useAuth()
  .hydrate()
  .then(() => {
    createApp(App).use(router).mount('#app')
  })
