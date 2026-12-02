import {count, formData, start} from "../data/config.data";
import {LoadConfigs, SaveConfigs, Start, GetListenData, Close} from "../../bindings/changeme/app";
import {ElMessage} from "element-plus";
import {ref} from "vue";

export const activeText = ref<string>("运行中")
export const inactiveText = ref<string>("未启动")
export const loadingStatus = ref<boolean>(false)

export const SaveConfig = async ()=>{
    const configData = {
        listenPort: count.value,
        configs: formData.value,
    }
    const res = await SaveConfigs(configData)
    if (res.Code !== 200){
        ElMessage.error(res.Message)
    }else {
        ElMessage.success(res.Message)
    }
    await LoadConfig()
}

export const LoadConfig = async ()=>{
    loadingStatus.value = true
    const res = await LoadConfigs()
    if (res.Code !== 200){
        ElMessage.error(res.Message)
    }
    formData.value = res.Data?.configs || []
    count.value = res.Data?.listenPort || 0
    await GetListen()
    loadingStatus.value = false
}

export const StartListen = async ()=>{
    loadingStatus.value = true
    const res = await Start({listenPort: count.value, configs: formData.value})
    if (res.Code !== 200){
        ElMessage.error(res.Message)
    }else {
        ElMessage.success(res.Message)
        start.value = res.Data?.listenStatus || false
        activeText.value = res.Data?.listenMessage || ""
    }
    await GetListen()
    loadingStatus.value = false
}

export const Stop = async ()=>{
    loadingStatus.value = true
    const res = await Close()
    if (res.Code !== 200){
        ElMessage.error(res.Data?.listenMessage || "")
    }else {
        ElMessage.success(res.Message)
        start.value = res.Data?.listenStatus || false
        inactiveText.value = res.Data?.listenMessage || ""
    }
    loadingStatus.value = false
}

export const GetListen = async ()=>{
    const res = await GetListenData()
    start.value = res.Data?.listenStatus || false
    if (res.Data?.listenStatus){
    activeText.value = res.Data?.listenMessage || ""
    }else {
        inactiveText.value = res.Data?.listenMessage || ""
    }
}
