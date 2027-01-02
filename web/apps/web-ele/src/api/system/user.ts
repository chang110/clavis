/* 约定
 * 职责：系统用户 API 封装（列表、详情、增改删、重置密码、启停用）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace UserApi {
  export interface UserItem {
    avatar: string;
    createdAt: null | string;
    email: string;
    id: number;
    nickname: string;
    phone: string;
    remark: string;
    roleIds: number[];
    status: number;
    updatedAt: null | string;
    username: string;
  }

  export interface ListParams {
    keyword?: string;
    page?: number;
    pageSize?: number;
    roleId?: number;
    status?: number;
  }

  export interface ListResult {
    list: UserItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface CreateParams {
    avatar?: string;
    email?: string;
    nickname?: string;
    password: string;
    phone?: string;
    remark?: string;
    roleIds?: number[];
    status?: number;
    username: string;
  }

  export interface UpdateParams {
    avatar?: string;
    email?: string;
    nickname?: string;
    phone?: string;
    remark?: string;
    roleIds?: number[];
    status?: number;
  }
}

export async function getUserListApi(params?: UserApi.ListParams) {
  return requestClient.get<UserApi.ListResult>('/system/users', { params });
}

export async function getUserApi(id: number) {
  return requestClient.get<UserApi.UserItem>(`/system/users/${id}`);
}

export async function createUserApi(data: UserApi.CreateParams) {
  return requestClient.post<UserApi.UserItem>('/system/users', data);
}

export async function updateUserApi(id: number, data: UserApi.UpdateParams) {
  return requestClient.put<UserApi.UserItem>(`/system/users/${id}`, data);
}

export async function deleteUserApi(id: number) {
  return requestClient.delete(`/system/users/${id}`);
}

export async function resetUserPasswordApi(id: number, password: string) {
  return requestClient.put(`/system/users/${id}/password`, { password });
}

export async function updateUserStatusApi(id: number, status: number) {
  return requestClient.put(`/system/users/${id}/status`, { status });
}
