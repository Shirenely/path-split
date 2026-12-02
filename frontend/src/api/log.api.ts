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

const MAX_DETAIL_CHARS = 20_000

export function formatBody(raw: unknown): string {
    if (raw === null || raw === undefined || raw === "") return "-"
    let s = String(raw)
    // 超大正文先截断，避免弹窗卡顿
    let truncated = false
    if (s.length > MAX_DETAIL_CHARS) {
        s = s.slice(0, MAX_DETAIL_CHARS)
        truncated = true
    }
    try {
        const pretty = JSON.stringify(JSON.parse(s), null, 2)
        return truncated ? pretty + "\n...[truncated]" : pretty
    } catch {
        return truncated ? s + "\n...[truncated]" : s
    }
}