/* 约定
 * 职责：菜单接口封装：获取全部可访问菜单路由。
 * 该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
 * 禁止事项：避免引入其他开源管理框架命名；生成/上游文件保持最小改动。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import type { RouteRecordStringComponent } from '@vben/types';

import { requestClient } from '#/api/request';

export const MENU_TITLE_KEYS: Record<string, string> = {
  Dashboard: 'menu.dashboard',
  DashboardHome: 'menu.dashboardHome',
  System: 'menu.system',
  SystemUser: 'menu.systemUser',
  SystemRole: 'menu.systemRole',
  SystemMenu: 'menu.systemMenu',
  SystemApi: 'menu.systemApi',
  SystemDict: 'menu.systemDict',
  Example: 'menu.example',
  ExampleArticle: 'menu.exampleArticle',
};

function localizeMenuTitles(
  items: RouteRecordStringComponent[],
): RouteRecordStringComponent[] {
  return items.map((item) => {
    const next: RouteRecordStringComponent = { ...item };
    if (next.meta) {
      const title = next.meta.title;
      if (typeof title === 'string' && MENU_TITLE_KEYS[title]) {
        next.meta = { ...next.meta, title: MENU_TITLE_KEYS[title] };
      }
    }
    if (Array.isArray(next.children)) {
      next.children = localizeMenuTitles(next.children);
    }
    return next;
  });
}

/**
 * 获取用户所有菜单
 */
export async function getAllMenusApi() {
  const menus = await requestClient.get<RouteRecordStringComponent[]>(
    '/menu/all',
  );
  return localizeMenuTitles(menus);
}
