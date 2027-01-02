/* 约定
 * 职责：系统角色 API 封装（角色 CRUD、菜单分配、接口分配）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace RoleApi {
  export interface RoleItem {
    code: string;
    createdAt: null | string;
    id: number;
    name: string;
    remark: string;
    sort: number;
    status: number;
    updatedAt: null | string;
  }

  export interface ListParams {
    keyword?: string;
    page?: number;
    pageSize?: number;
    status?: number;
  }

  export interface ListResult {
    list: RoleItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface MenuBinding {
    menuIds: number[];
  }

  export interface ApiBinding {
    apiIds: number[];
  }

  export interface SaveParams {
    code: string;
    name: string;
    remark?: string;
    sort?: number;
    status?: number;
  }
}

export async function getRoleListApi(params?: RoleApi.ListParams) {
  return requestClient.get<RoleApi.ListResult>('/system/roles', { params });
}

export async function getRoleApi(id: number) {
  return requestClient.get<RoleApi.RoleItem>(`/system/roles/${id}`);
}

export async function createRoleApi(data: RoleApi.SaveParams) {
  return requestClient.post<RoleApi.RoleItem>('/system/roles', data);
}

export async function updateRoleApi(id: number, data: RoleApi.SaveParams) {
  return requestClient.put<RoleApi.RoleItem>(`/system/roles/${id}`, data);
}

export async function deleteRoleApi(id: number) {
  return requestClient.delete(`/system/roles/${id}`);
}

export async function getRoleMenusApi(id: number) {
  return requestClient.get<RoleApi.MenuBinding>(`/system/roles/${id}/menus`);
}

export async function updateRoleMenusApi(id: number, menuIds: number[]) {
  return requestClient.put<Record<string, never>>(`/system/roles/${id}/menus`, { menuIds });
}

export async function getRoleApisApi(id: number) {
  return requestClient.get<RoleApi.ApiBinding>(`/system/roles/${id}/apis`);
}

export async function updateRoleApisApi(id: number, apiIds: number[]) {
  return requestClient.put<Record<string, never>>(`/system/roles/${id}/apis`, { apiIds });
}
