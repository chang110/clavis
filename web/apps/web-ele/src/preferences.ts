/* 约定
 * 职责：Vben 应用偏好覆盖，限定 Clavis 的应用名、后端权限模式、刷新令牌与默认首页。
 * 该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
 * 禁止事项：避免引入其他开源管理框架命名；上游文件保持最小改动。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { defineOverridesPreferences } from '@vben/preferences';

export const overridesPreferences = defineOverridesPreferences({
  app: {
    accessMode: 'backend',
    defaultAvatar: '/clavis-avatar.svg',
    defaultHomePath: '/dashboard/index',
    enableCheckUpdates: false,
    enableRefreshToken: true,
    name: import.meta.env.VITE_APP_TITLE || 'Clavis',
  },
  copyright: {
    companyName: 'Clavis',
    companySiteLink: '',
    enable: false,
  },
  logo: {
    source: '/clavis-logo.svg',
  },
  theme: {
    mode: 'light',
  },
});
