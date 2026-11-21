import { createApp } from 'vue'
import App from './App.vue'
import '@wailsio/runtime'
import ElementPlus from 'element-plus'
import * as ElementIcons from '@element-plus/icons-vue'
import 'element-plus/dist/index.css'
const app = createApp(App)
for (const[key,component] of Object.entries(ElementIcons)){
    app.component(key,component)
}
app.use(ElementPlus).mount('#app')
