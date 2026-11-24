import {ref} from "vue";

export interface FormData {
    id: number;
    port: number;
    prefix: string;
}
export const isFullScreen = ref<boolean>(false)
export const count = ref<number>(1)
export const formData = ref<FormData[]>([
    {
        id: 1,
        port: 8080,
        prefix: "/api",
    },
])
export const addMapping= async ()=>{
    formData.value.push({
        id: count.value,
        port: null,
        prefix: "",
    })
}