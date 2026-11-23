<template>
  <el-container>
    <div id="menu" @dblclick="onMenuClick">
      <div class="control" >
        <button @click="Window.Minimise()"><el-icon><SemiSelect/></el-icon></button>
        <button @click="toggleFullScreen">
          <el-icon v-if="isFullScreen" ><CopyDocument/></el-icon>
          <el-icon v-else><FullScreen/></el-icon>
        </button>
        <button @click="Window.Close()"><el-icon><CloseBold/></el-icon></button>
      </div>
    </div>
    <div class="card">
       <el-card>
         <div class="config">
           <div class="config-item">
             <el-input class="config-input" type="number" :min="1" :max="65536" v-model="count" placeholder=" " />
             <label class="config-label">监听端口</label>
             <el-button class="config-button" >添加映射</el-button>
           </div>
         </div>
         <hr>
         <div class="map">
           <el-table :data="formData">
             <el-table-column align="center" label="前缀" prop="prefix"></el-table-column>
             <el-table-column align="center" label="端口" prop="port"></el-table-column>
             <el-table-column align="center" label="操作" prop="action">
               <template #default="scope">
                 <el-button size="small" type="danger" :icon="Delete"></el-button>
               </template>
             </el-table-column>
           </el-table>
         </div>
       </el-card>
    </div>
  </el-container>
</template>

<script setup lang="ts">
import {ref} from "vue";
import {Window} from "@wailsio/runtime";
import {CloseBold, CopyDocument, Delete, FullScreen, SemiSelect} from "@element-plus/icons-vue";
interface FormData {
  id: number;
  port: number;
  prefix: string;
}

const isFullScreen = ref<boolean>(false)
const count = ref<number>(1)
const formData = ref<FormData[]>([
    {
      id: 1,
      port: 8080,
      prefix: "/api",
    },
])

const toggleFullScreen = async () => {
  await Window.ToggleMaximise()
  isFullScreen.value = !isFullScreen.value
}
// 双击菜单栏切换全屏
const onMenuClick = (event: MouseEvent) => {
  const el = event.target as HTMLElement
  if (el.closest('.control') ) return
  toggleFullScreen()
}

</script>
<style scoped src="../src/control.css"/>
<style scoped>
:deep(.el-card__body){
  padding: 0;
}
.card{
  flex: 1;
  width: 100%;
}
.el-card{
  width: 100%;
  height: 100%;
  border-radius: 0;
}
.config{
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-top: 1rem;
  padding-bottom: 0.5rem;
  border-radius: 1rem;
}
.config-item{
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 5rem;
  justify-content: space-between;
}
.config-item :deep(.el-input__wrapper:hover),
.config-item :deep(.el-input__wrapper.is-focus){
  box-shadow: 0 0 0 1px #b88230 inset;
}
.config-item :deep(.el-input__wrapper){
  border-radius: 16px;
}
.config-item .el-input{
  width: 100%;
  max-width: 160px;
  position: relative;
}
.config-label{
  position: absolute;
  font-size: 16px;
  pointer-events: none;
  padding: 0  0.5rem;
  color: #73767a;
  transform: translate(40%, -10%);
  background: transparent;
  transition: transform 0.3s ease-in, color 0.3s ease-in, font-size 0.3s ease-in;
  will-change: transform, color, font-size;
}
.config-input:hover ~ .config-label{
  font-size: 12px;
  background-color: #ffffff;
  transform: translate(30%,-110%);
  color: #b88230;
}

:global(input[type="number"]::-webkit-inner-spin-button),
:global(input[type="number"]::-webkit-outer-spin-button) {
  -webkit-appearance: none;
  margin: 0;
}
</style>

