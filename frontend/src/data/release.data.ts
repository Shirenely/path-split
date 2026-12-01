import {ref} from "vue";

export  interface ReleaseInfo{
    currentVersion: string;
    latestVersion: string;
    downloadURL:string;
    hasRelease:boolean;
    releaseNotes:string;
}
export const release = ref<boolean>(false)


export const closeRelease = async () => {
    release.value = false
}

export const releaseData = ref<ReleaseInfo>()
