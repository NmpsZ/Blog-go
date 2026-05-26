import { createApp } from 'vue'
// import './style.css'
import router from './router/index.js';
import App from './App.vue'

const app = createApp(App);

// Use router
app.use(router);
app.mount('#app');
