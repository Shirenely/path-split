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
         <div class="input-box">
           <el-input type="number" placeholder=" " v-model="count" :min="1" :max="65536"></el-input>
           <label class="input-style" :class="{ 'is-active': count }"/>
         </div>
        <hr style="margin-top: 1rem"/>
        <el-form :model="formData">
           <el-form-item v-for="item in formData" :key="item.id">
             <el-input v-model="item.prefix" placeholder="pr"></el-input>
             <el-input v-model="item.port" placeholder="port"></el-input>
           </el-form-item>
        </el-form>
      </el-card>
    </div>
  </el-container>
</template>

<script setup lang="ts">
import {ref} from "vue";
import {Window} from "@wailsio/runtime";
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
<style scoped>
.el-container{
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
}
#menu {
  --wails-draggable: drag;
  width: 100%;
  height: 2rem;
  background-color: #f1e7db;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}
.control{
  display: flex;
  align-items: center;
  justify-content: space-around;
  height: 100%;
  --wails-draggable: no-drag;
  gap: 0.3rem;
}
.control button{
  border: none;
  background-color: transparent;
  cursor: pointer;
  text-align: center;
  width: 2rem;
  height: 100%;
}
.control button:hover{
  background-color: #ddd3c9;
}

.control button:last-child:hover{
  background-color: #FF0000;
}
.card{
  width: 100%;
  flex: 1;
  background-color: #fffdf8;
}
.input-box{
  width: 320px;
  position: relative;
  margin-top: 12px;
}
.input-box :deep(.el-input__wrapper){
  height: 2.5rem;
  border-radius: 16px;
}
.input-box :deep(.el-input__wrapper.is-focus){
  box-shadow: 0 0 0 1px #b88230 inset!important;
}
.input-box :deep(input[type='number'])::-webkit-inner-spin-button,
.input-box :deep(input[type='number'])::-webkit-outer-spin-button{
  -webkit-appearance: none;
  margin: 0;
}
.input-box .input-style{
  pointer-events: none;
}

.input-box .input-style:after{
  content: '监听端口';
  position: absolute;
  top: 50%;
  left: 3.5rem;
  font-size: 16px;
  transform: translate(-50%, -50%);
  transition: all 0.3s ease-in-out;
}
.input-box:hover .input-style:after,
.input-box:has(.el-input__wrapper.is-focus) .input-style:after,
.input-box .input-style.is-active:after{
  top: -2px;
  font-size: 14px;
  left: 1rem;
  background-color: #ffffff;
  padding: 0 0.5rem;
  color: #b86b3c;
  font-weight: bolder;
  transform: translateY(-50%);
}

.el-form-item{
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  width: 100%;
}

.el-form-item :deep(.el-form-item__content){
  width: 100%;
  gap: 10vw;
}
.el-form-item .el-input{
  flex: 1 1 0;
  width: auto;
  max-width: 320px;
}
.el-form-item :deep(.el-input__wrapper){
  height: 2.5rem;
  border-radius: 16px;
}

</style>

