/* 约定
 * 职责：字典类型与字典数据 API 封装（CRUD 与按类型查询）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace DictApi {
  export interface DictTypeItem {
    code: string;
    createdAt: null | string;
    id: number;
    name: string;
    remark: string;
    status: number;
    updatedAt: null | string;
  }

  export interface DictDataItem {
    createdAt: null | string;
    id: number;
    label: string;
    remark: string;
    sort: number;
    status: number;
    typeCode: string;
    updatedAt: null | string;
    value: string;
  }

  export interface TypeListParams {
    keyword?: string;
    page?: number;
    pageSize?: number;
    status?: number;
  }

  export interface TypeListResult {
    list: DictTypeItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface TypeSaveParams {
    code: string;
    name: string;
    remark?: string;
    status?: number;
  }

  export interface DataListParams {
    keyword?: string;
    page?: number;
    pageSize?: number;
    status?: number;
    typeCode?: string;
  }

  export interface DataListResult {
    list: DictDataItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface DataSaveParams {
    label: string;
    remark?: string;
    sort?: number;
    status?: number;
    typeCode: string;
    value: string;
  }
}

export async function getDictTypeListApi(params?: DictApi.TypeListParams) {
  return requestClient.get<DictApi.TypeListResult>('/system/dict-types', { params });
}

export async function createDictTypeApi(data: DictApi.TypeSaveParams) {
  return requestClient.post<DictApi.DictTypeItem>('/system/dict-types', data);
}

export async function updateDictTypeApi(id: number, data: DictApi.TypeSaveParams) {
  return requestClient.put<DictApi.DictTypeItem>(`/system/dict-types/${id}`, data);
}

export async function deleteDictTypeApi(id: number) {
  return requestClient.delete(`/system/dict-types/${id}`);
}

export async function getDictDataListApi(params?: DictApi.DataListParams) {
  return requestClient.get<DictApi.DataListResult>('/system/dict-data', { params });
}

export async function createDictDataApi(data: DictApi.DataSaveParams) {
  return requestClient.post<DictApi.DictDataItem>('/system/dict-data', data);
}

export async function updateDictDataApi(id: number, data: DictApi.DataSaveParams) {
  return requestClient.put<DictApi.DictDataItem>(`/system/dict-data/${id}`, data);
}

export async function deleteDictDataApi(id: number) {
  return requestClient.delete(`/system/dict-data/${id}`);
}

export async function getDictByTypeApi(typeCode: string) {
  return requestClient.get<DictApi.DictDataItem[]>(`/system/dicts/${typeCode}`);
}
