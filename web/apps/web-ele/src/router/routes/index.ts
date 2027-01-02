import type { RouteRecordRaw } from 'vue-router';

import { traverseTreeValues } from '@vben/utils';

import { coreRoutes, fallbackNotFoundRoute } from './core';

/** 业务路由由后端 /menu/all 下发，这里只保留登录与兜底等核心路由 */
const routes: RouteRecordRaw[] = [...coreRoutes, fallbackNotFoundRoute];

/** 核心路由名称，不需要进入权限拦截 */
const coreRouteNames = traverseTreeValues(coreRoutes, (route) => route.name);

/** 后端菜单模式下由访问控制生成业务路由 */
const accessRoutes: RouteRecordRaw[] = [];
export { accessRoutes, coreRouteNames, routes };
