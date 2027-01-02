/* 约定
 * 职责：用户信息接口封装：获取当前登录用户、更新个人资料与修改密码，并规范化数字 userId。
 * 该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
 * 禁止事项：避免引入其他开源管理框架命名；上游文件保持最小改动。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import type { UserInfo } from '@vben/types';

import { requestClient } from '#/api/request';

export namespace ProfileApi {
  /** 当前用户完整信息（含个人资料字段） */
  export interface ProfileInfo extends UserInfo {
    createdAt?: null | string;
    email: string;
    phone: string;
  }

  /** 更新个人资料参数 */
  export interface UpdateProfileParams {
    avatar?: string;
    email?: string;
    phone?: string;
    realName: string;
  }

  /** 修改密码参数 */
  export interface UpdatePasswordParams {
    newPassword: string;
    oldPassword: string;
  }
}

interface RawUserInfo extends Omit<ProfileApi.ProfileInfo, 'userId'> {
  userId: number | string;
}

function normalizeProfile(info: RawUserInfo): ProfileApi.ProfileInfo {
  return {
    ...info,
    userId: String(info.userId),
  } as ProfileApi.ProfileInfo;
}

/**
 * 获取用户信息
 */
export async function getUserInfoApi() {
  const info = await requestClient.get<RawUserInfo>('/user/info');
  return normalizeProfile(info);
}

/**
 * 更新当前用户个人资料
 */
export async function updateProfileApi(data: ProfileApi.UpdateProfileParams) {
  const info = await requestClient.put<RawUserInfo>('/user/profile', data);
  return normalizeProfile(info);
}

/**
 * 修改当前用户密码
 */
export async function updatePasswordApi(
  data: ProfileApi.UpdatePasswordParams,
) {
  return requestClient.put('/user/password', data);
}
