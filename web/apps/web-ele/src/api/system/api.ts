/* 约定
 * 职责：系统接口管理 API 封装（接口 CRUD 与路由同步）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace ApiApi {
  export interface ApiItem {
    createdAt: null | string;
    group: string;
    id: number;
    method: string;
    name: string;
    path: string;
    remark: string;
    updatedAt: null | string;
  }

  export interface ListParams {
    group?: string;
    keyword?: string;
    method?: string;
    page?: number;
    pageSize?: number;
  }

  export interface ListResult {
    list: ApiItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface ApiSaveParams {
    group?: string;
    method: string;
    name: string;
    path: string;
    remark?: string;
  }
}

export async function getApiListApi(params?: ApiApi.ListParams) {
  return requestClient.get<ApiApi.ListResult>('/system/apis', { params });
}

export async function createApiApi(data: ApiApi.ApiSaveParams) {
  return requestClient.post<ApiApi.ApiItem>('/system/apis', data);
}

export async function updateApiApi(id: number, data: ApiApi.ApiSaveParams) {
  return requestClient.put<ApiApi.ApiItem>(`/system/apis/${id}`, data);
}

export async function deleteApiApi(id: number) {
  return requestClient.delete(`/system/apis/${id}`);
}

export async function syncApi() {
  return requestClient.post<{ added: number }>('/system/apis/sync');
}
