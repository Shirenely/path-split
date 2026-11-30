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

export const data= ref<LogColumn[]>([]);
