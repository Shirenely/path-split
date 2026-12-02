import {ref} from "vue";

export  interface ReleaseInfo{
    currentVersion: string;
    latestVersion: string;
    downloadURL:string;
    hasRelease:boolean;
    releaseNotes:string;
}
export const release = ref<boolean>(false)
export const releaseData = ref<ReleaseInfo>()
export const isDownload = ref<boolean>(false)
export const localSetupPath = ref<string>("")
export const isLoading = ref<boolean>(false)

export const downloadPercent = ref(0)
export const installPercent = ref(0)
export const updating =ref<boolean>(false)
export const progressMessage = ref("");

export const closeRelease = async () => {
    if (updating.value) return;
    release.value = false
}

