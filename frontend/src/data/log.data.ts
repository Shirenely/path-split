import {Column} from "element-plus";

export interface Log {
    Time: string;
    Level: string;
    Prefix: string;
    Mapping: string;
    URL: string;
    RequestMethod: string;
    RequestBody: string;
    ResponseBody: string;
    ResponseStatus: string;
}

export interface LogColumn {
    Time: string;
    Level: string;
    Prefix: string;
    Mapping: string;
    RequestMethod: string;
    ResponseStatus: string;
}

export const data: LogColumn[] = [
    { Time: 'Time', Level: 'Level', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'Request Method', ResponseStatus: 'Response Status' },
    { Time: '2023-01-01 00:00:00', Level: 'INFO', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'GET', ResponseStatus: '200 OK' },
    { Time: '2023-01-01 00:01:00', Level: 'ERROR', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'POST', ResponseStatus: '500 Internal Server Error' },
    { Time: '2023-01-01 00:02:00', Level: 'WARN', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'PUT', ResponseStatus: '404 Not Found' },
    { Time: '2023-01-01 00:03:00', Level: 'DEBUG', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'DELETE', ResponseStatus: '204 No Content' },
    { Time: '2023-01-01 00:04:00', Level: 'INFO', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'PATCH', ResponseStatus: '200 OK' },
    { Time: '2023-01-01 00:05:00', Level: 'ERROR', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'POST', ResponseStatus: '500 Internal Server Error' },
    { Time: '2023-01-01 00:06:00', Level: 'INFO', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'GET', ResponseStatus: '200 OK' },
    { Time: '2023-01-01 00:07:00', Level: 'INFO', Prefix: 'Prefix', Mapping: 'Mapping', RequestMethod: 'POST', ResponseStatus: '200 OK' },
];
