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
             <el-input type="number" :min="1" :max="65536" v-model="count" placeholder=" " />
             <el-button>Submit</el-button>
           </div>
         </div>
       </el-card>
    </div>
  </el-container>
</template>

<script setup lang="ts">
import {ref} from "vue";
import {Window} from "@wailsio/runtime";
import {CloseBold, CopyDocument, FullScreen, SemiSelect} from "@element-plus/icons-vue";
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
  padding: 0.5rem;
}
.config-item{
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 5rem;
  justify-content: space-between;
}
.config-item .el-input{
  width: 100%;
  max-width: 160px;
}



</style>

