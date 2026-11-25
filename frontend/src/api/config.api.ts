import {formData} from "../data/config.data";
import {LoadConfigs, SaveConfigs} from "../../bindings/changeme/app";
import {ElMessage} from "element-plus";

export const SaveConfig = async ()=>{
    const res = await SaveConfigs(formData.value)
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
    formData.value = res.Data || [];
}
