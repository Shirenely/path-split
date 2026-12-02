import {
    downloadPercent,
    installPercent,
    isDownload,
    isLoading,
    localSetupPath, progressMessage,
    release,
    releaseData, updating
} from "../data/release.data";
import {ApplyRelease, CheckRelease, DownloadRelease} from "../../bindings/changeme/app";
import {ElMessage} from "element-plus";

export const openRelease = async () => {
    isLoading.value = true
    release.value = true

    downloadPercent.value=0
    installPercent.value=0
    updating.value=false
    progressMessage.value = ""

    const res = await CheckRelease()
    releaseData.value = res.Data
    isLoading.value = false

}

export const downloadRelease = async () => {
    const url = releaseData.value?.downloadURL
    if (!url){
        ElMessage.warning("没有可下载的安装包")
        return
    }
    isDownload.value = true
    try {
        const res = await DownloadRelease(url)
        if (res.Code !== 200){
            ElMessage.error(res.Message)
            return
        }
        localSetupPath.value = res.Data?.filePath || ""

        const apply = await ApplyRelease(localSetupPath.value)
        if (apply.Code !== 200){
            ElMessage.error(apply.Message)
            return
        }
        ElMessage.success(apply.Message)
    } catch (err) {
        ElMessage.warning(String(err))
    } finally {
        isDownload.value = false
    }
}
