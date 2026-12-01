import {GetLogs, GetDetailLog} from "../../bindings/changeme/app";
import {data, detailData} from "../data/log.data";
import {ElMessage} from "element-plus";
export const GetLogList = async () =>{
    const res = await GetLogs()
    if (res.Code !== 200) ElMessage.warning(res.Message)
    data.value = res.Data ?? []

}

export const GetLog = async (id :number)=>{
    const res = await GetDetailLog(id)
    if (res.Code !== 200) ElMessage.warning(res.Message)
    detailData.value = res.Data
}

export function formatBody(raw:unknown):string{
    if (raw === null || raw === undefined) return "-"
    const s = String(raw)
    try {
        return JSON.stringify(JSON.parse(s), null, 2)
    } catch (e) {
        return s
    }
}