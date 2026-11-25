import {ref} from "vue";

export interface Config {
    id: number;
    port: number;
    prefix: string;
    status?: boolean | null;
    statusMessage?: string;
}
export interface ConfigData {
    listenPort: number;
    configs: Config[];
}
export const isFullScreen = ref<boolean>(false)
export const count = ref<number>(1)
export const start = ref<boolean>(false)
export const formData = ref<Config[]>([
    {
        id: 1,
        port: 8080,
        prefix: "/api",
        status: true,
        statusMessage: "",
    },
])
export const addMapping= async ()=>{
    const last = formData.value.at(-1)
    formData.value.push({
        id: (last?.id || 0) + 1,
        port: 0,
        prefix: "",
        status: false,
        statusMessage: "",
    })
}

export const deleteMapping= async (id: number)=>{
    const number = formData.value.findIndex((item)=>item.id === id);
    if (number !== -1){
        formData.value.splice(number, 1);
    }
    let newIndex = 0
    formData.value.forEach((item, index)=>{
        item.id = newIndex + 1
        newIndex += 1;
    })

}
