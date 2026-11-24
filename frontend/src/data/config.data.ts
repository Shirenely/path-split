import {ref} from "vue";

export interface FormData {
    id: number;
    port: number;
    prefix: string;
    status: boolean;
}
export const isFullScreen = ref<boolean>(false)
export const count = ref<number>(1)
export const start = ref<boolean>(false)
export const formData = ref<FormData[]>([
    {
        id: 1,
        port: 8080,
        prefix: "/api",
        status: true,
    },
])
export const addMapping= async ()=>{
    formData.value.push({
        id: count.value,
        port: null,
        prefix: "",
    })
}