import {release, releaseData} from "../data/release.data";
import {CheckRelease} from "../../bindings/changeme/app";
import {ElMessage} from "element-plus";

export const openRelease = async () => {
    release.value = true
    CheckRelease().then((res) => {
        releaseData.value = res.Data
    }).catch((err) => {
        ElMessage.warning(err)
    })

}
