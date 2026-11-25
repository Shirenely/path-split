import {count, formData} from "../data/config.data";
import {LoadConfigs, SaveConfigs} from "../../bindings/changeme/app";
import {ElMessage} from "element-plus";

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
}

export const LoadConfig = async ()=>{
    const res = await LoadConfigs()
    if (res.Code !== 200){
        ElMessage.error(res.Message)
    }
    formData.value = res.Data?.configs || []
    count.value = res.Data?.listenPort || 0
}
