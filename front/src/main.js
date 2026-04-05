import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import Vue3Toastify, { toast } from 'vue3-toastify'
import 'vue3-toastify/dist/index.css';
import {createPinia} from "pinia";

const app = createApp(App)

app.use(router)

app.use(Vue3Toastify,{
 position:"top-right",
    autoclose:3000

})
const pinia =createPinia()
app.use(pinia)

app.mount('#app')
