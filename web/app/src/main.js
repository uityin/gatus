import { createApp } from 'vue'
import App from './App.vue'
import './index.css'
import router from './router'
import { installTimezone } from './utils/timezone'

installTimezone()

createApp(App).use(router).mount('#app')
