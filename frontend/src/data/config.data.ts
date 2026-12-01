import {ref} from "vue";
import {GetLog} from "../api/log.api";

export interface Config {
    id: number;
    port: number;
    prefix: string;
    target: string | undefined;
    strip: boolean | null | undefined;
    status: boolean | null | undefined;
    statusMessage: string | undefined;
}
export interface ConfigData {
    listenPort: number;
    configs: Config[];
}
export const dialogVisible = ref<boolean>(false)
export const isFullScreen = ref<boolean>(false)
export const count = ref<number>(1)
export const start = ref<boolean>(false)
export const formData = ref<Config[]>([])
export const addMapping= async ()=>{
    const last = formData.value.at(-1)
    formData.value.push({
        id: (last?.id || 0) + 1,
        port: 0,
        prefix: "",
        target:"",
        strip:false,
        status: false,
        statusMessage: "unknown",
    })
}

export const openDialog = async (id:number)=>{
    dialogVisible.value = true
    await GetLog(id)
}

export const closeDialog = async ()=>{
    dialogVisible.value = false
}

export const deleteMapping= async (id: number)=>{
    const number = formData.value.findIndex((item)=>item.id === id);
    if (number !== -1){
        formData.value.splice(number, 1);
    }
    let newIndex = 0
    formData.value.forEach((item, index)=>{
        item.id = newIndex + 1
        newIndex += 1;
    })

}
