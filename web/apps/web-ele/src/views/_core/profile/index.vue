<!-- 约定
职责：个人中心页面（Vben Profile 布局）：基本设置、安全设置、修改密码，对接当前登录用户自己的资料与密码接口。
该改哪里：调整个人资料字段、校验或安全信息展示时编辑本文件；接口在 src/api/core/user.ts。
禁止事项：不要写死 mock 用户资料；不要在页面展示密码哈希；头像/昵称更新后需同步用户 store。
相关文档：docs/frontend.md、docs/extension.md、docs/permissions.md、AGENTS.md
-->
<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { ProfileApi } from '#/api';

import { computed, onMounted, ref } from 'vue';

import {
  Profile,
  ProfileBaseSetting,
  ProfilePasswordSetting,
  ProfileSecuritySetting,
} from '@vben/common-ui';
import { useUserStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { ElMessage } from 'element-plus';

import { z } from '#/adapter/form';
import { getUserInfoApi, updatePasswordApi, updateProfileApi } from '#/api';
import { $t } from '#/locales';

defineOptions({ name: 'Profile' });

const userStore = useUserStore();

const tabsValue = ref('basic');
const profile = ref<null | ProfileApi.ProfileInfo>(null);
const baseSettingRef = ref<InstanceType<typeof ProfileBaseSetting> | null>(null);
const passwordSettingRef = ref<
  InstanceType<typeof ProfilePasswordSetting> | null
>(null);

const tabs = computed(() => [
  { label: $t('page.profile.basic'), value: 'basic' },
  { label: $t('page.profile.security'), value: 'security' },
  { label: $t('page.profile.password'), value: 'password' },
]);

const baseFormSchema = computed((): VbenFormSchema[] => [
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      disabled: true,
    },
    fieldName: 'username',
    label: $t('page.profile.username'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.realNamePlaceholder'),
    },
    fieldName: 'realName',
    label: $t('page.profile.realName'),
    rules: z
      .string()
      .min(1, $t('page.profile.realNameRequired'))
      .max(64, $t('page.profile.realNameLength')),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.emailPlaceholder'),
    },
    fieldName: 'email',
    label: $t('page.profile.email'),
    rules: z
      .union([
        z.literal(''),
        z.string().email($t('page.profile.emailInvalid')),
      ])
      .optional(),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.phonePlaceholder'),
    },
    fieldName: 'phone',
    label: $t('page.profile.phone'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.avatarPlaceholder'),
    },
    fieldName: 'avatar',
    label: $t('page.profile.avatar'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      disabled: true,
    },
    fieldName: 'createdAt',
    label: $t('page.profile.createdAt'),
  },
]);

const passwordFormSchema = computed((): VbenFormSchema[] => [
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.oldPasswordPlaceholder'),
      showPassword: true,
      type: 'password',
    },
    fieldName: 'oldPassword',
    label: $t('page.profile.oldPassword'),
    rules: z.string().min(1, $t('page.profile.oldPasswordRequired')),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.newPasswordPlaceholder'),
      showPassword: true,
      type: 'password',
    },
    fieldName: 'newPassword',
    label: $t('page.profile.newPassword'),
    rules: z
      .string()
      .min(1, $t('page.profile.newPasswordRequired'))
      .min(6, $t('page.profile.newPasswordLength'))
      .max(64, $t('page.profile.newPasswordLength')),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.profile.confirmPasswordPlaceholder'),
      showPassword: true,
      type: 'password',
    },
    dependencies: {
      rules(values) {
        const { newPassword } = values;
        return z
          .string()
          .min(1, $t('page.profile.confirmPasswordRequired'))
          .refine(
            (value) => value === newPassword,
            $t('page.profile.passwordMismatch'),
          );
      },
      triggerFields: ['newPassword'],
    },
    fieldName: 'confirmPassword',
    label: $t('page.profile.confirmPassword'),
  },
]);

const securityFormSchema = computed(() => {
  const phone = profile.value?.phone ?? '';
  const email = profile.value?.email ?? '';
  return [
    {
      description: $t('page.profile.securityAccountPasswordDesc'),
      fieldName: 'accountPassword',
      label: $t('page.profile.securityAccountPassword'),
      value: true,
    },
    {
      description: phone
        ? $t('page.profile.securityPhoneBound', { phone: maskPhone(phone) })
        : $t('page.profile.securityPhoneUnbound'),
      fieldName: 'securityPhone',
      label: $t('page.profile.securityPhone'),
      value: !!phone,
    },
    {
      description: email
        ? $t('page.profile.securityEmailBound', { email })
        : $t('page.profile.securityEmailUnbound'),
      fieldName: 'securityEmail',
      label: $t('page.profile.securityEmail'),
      value: !!email,
    },
  ];
});

function maskPhone(phone: string) {
  return phone.replace(/^(\d{3})\d{4}(\d{4})$/, '$1****$2');
}

function fillBaseForm(info: ProfileApi.ProfileInfo) {
  void baseSettingRef.value?.getFormApi().setValues({
    avatar: info.avatar ?? '',
    createdAt: info.createdAt ? formatDateTime(info.createdAt) : '',
    email: info.email ?? '',
    phone: info.phone ?? '',
    realName: info.realName ?? '',
    username: info.username ?? '',
  });
}

async function loadProfile() {
  const info = await getUserInfoApi();
  profile.value = info;
  userStore.setUserInfo(info);
  fillBaseForm(info);
}

async function handleProfileSubmit(values: Record<string, any>) {
  const updated = await updateProfileApi({
    avatar: values.avatar ?? '',
    email: values.email ?? '',
    phone: values.phone ?? '',
    realName: values.realName ?? '',
  });
  profile.value = updated;
  userStore.setUserInfo(updated);
  fillBaseForm(updated);
  ElMessage.success($t('page.common.updateSuccess'));
}

async function handlePasswordSubmit(values: Record<string, any>) {
  await updatePasswordApi({
    newPassword: values.newPassword ?? '',
    oldPassword: values.oldPassword ?? '',
  });
  ElMessage.success($t('page.profile.passwordUpdated'));
  passwordSettingRef.value?.getFormApi().resetForm();
}

onMounted(loadProfile);
</script>

<template>
  <Profile
    v-model:model-value="tabsValue"
    :tabs="tabs"
    :title="$t('page.auth.profile')"
    :user-info="userStore.userInfo"
  >
    <template #content>
      <ProfileBaseSetting
        v-show="tabsValue === 'basic'"
        ref="baseSettingRef"
        class="max-w-xl"
        :form-schema="baseFormSchema"
        @submit="handleProfileSubmit"
      />
      <ProfileSecuritySetting
        v-show="tabsValue === 'security'"
        :form-schema="securityFormSchema"
      />
      <ProfilePasswordSetting
        v-show="tabsValue === 'password'"
        ref="passwordSettingRef"
        class="max-w-xl"
        :form-schema="passwordFormSchema"
        @submit="handlePasswordSubmit"
      />
    </template>
  </Profile>
</template>
