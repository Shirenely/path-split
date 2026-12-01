import {Column} from "element-plus";
import {ref} from "vue";

export interface Log {
    id: number;
    time: string;
    level: string;
    prefix: string;
    mapping: string;
    url: string;
    requestMethod: string;
    requestBody: string;
    responseBody: string;
    responseStatus: string;
}

export interface LogColumn {
    id: number;
    time: string;
    level: string;
    prefix: string;
    mapping: string;
    requestMethod: string;
    responseStatus: string;
}

export interface LogDetail {
    id: number;
    label:string,
    value: keyof Log
}

export const data= ref<LogColumn[]>([]);
export const detailColumn = ref<LogDetail[]>([
    {id:1, label:"时间",value: "time"},
    {id:2, label:"级别",value: "level"},
    {id:3, label:"前缀",value: "prefix"},
    {id:4, label:"映射",value: "mapping"},
    {id:5, label:"URL",value: "url"},
    {id:6, label:"请求方法",value: "requestMethod"},
    {id:7, label:"响应状态",value: "responseStatus"},
    {id:8, label:"请求体",value: "requestBody"},
    {id:9, label:"响应体",value: "responseBody"},
]);
export const detailData = ref<Log>();
