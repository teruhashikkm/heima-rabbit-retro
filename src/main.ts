import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/theme-chalk/src/index.scss'

import '@/styles/common.scss'

import App from './App.vue'
import router from './router'
import { lazyPlugin } from './directives'

const app = createApp(App);

app.use(ElementPlus);
app.use(createPinia());
app.use(router);
app.use(lazyPlugin);
app.mount('#app');
