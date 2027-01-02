/* 约定
 * 职责：系统菜单 API 封装（菜单树、详情、增改删）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace MenuApi {
  export type MenuType = 'button' | 'catalog' | 'menu';

  export interface MenuItem {
    affixTab: number;
    children?: MenuItem[];
    component: string;
    createdAt: null | string;
    forbiddenVisible: number;
    hidden: number;
    icon: string;
    id: number;
    keepAlive: number;
    name: string;
    orderNo: number;
    parentId: number;
    path: string;
    permission: string;
    redirect: string;
    status: number;
    type: MenuType;
    updatedAt: null | string;
  }

  export interface MenuListParams {
    keyword?: string;
    status?: number;
  }

  export interface MenuSaveParams {
    affixTab?: number;
    component?: string;
    forbiddenVisible?: number;
    hidden?: number;
    icon?: string;
    keepAlive?: number;
    name: string;
    orderNo?: number;
    parentId: number;
    path?: string;
    permission?: string;
    redirect?: string;
    status?: number;
    type: MenuType;
  }
}

export async function getMenuListApi(params?: MenuApi.MenuListParams) {
  return requestClient.get<MenuApi.MenuItem[]>('/system/menus', { params });
}

export async function getMenuApi(id: number) {
  return requestClient.get<MenuApi.MenuItem>(`/system/menus/${id}`);
}

export async function createMenuApi(data: MenuApi.MenuSaveParams) {
  return requestClient.post<MenuApi.MenuItem>('/system/menus', data);
}

export async function updateMenuApi(id: number, data: MenuApi.MenuSaveParams) {
  return requestClient.put<MenuApi.MenuItem>(`/system/menus/${id}`, data);
}

export async function deleteMenuApi(id: number) {
  return requestClient.delete(`/system/menus/${id}`);
}
