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
    const lastIndex = formData.value.findLastIndex((item)=>item.id);
    formData.value.push({
        id: formData.value[lastIndex].id+1,
        port: 0,
        prefix: "",
        status: false,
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
