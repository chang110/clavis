<!-- 约定
职责：用户新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：调整用户表单字段或校验时编辑本文件；角色选项由列表页传入。
禁止事项：不要在前端绕过后端校验；无 system:role:list 时不覆盖角色绑定；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { RoleApi } from '#/api/system/role';
import type { UserApi } from '#/api/system/user';

import { computed, nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { useAccessStore } from '@vben/stores';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import { createUserApi, updateUserApi } from '#/api/system/user';

defineOptions({ name: 'SystemUserForm' });

const emit = defineEmits<{ success: [] }>();

const accessStore = useAccessStore();
const canListRoles = computed(() =>
  accessStore.accessCodes.includes('system:role:list'),
);
const isEdit = ref(false);
const formData = ref<UserApi.UserItem>();
const roleOptions = ref<RoleApi.RoleItem[]>([]);

const schema: VbenFormSchema[] = [
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.usernamePlaceholder'),
    },
    dependencies: {
      rules: () =>
        isEdit.value
          ? null
          : z
              .string()
              .min(1, $t('page.system.user.usernameRequired'))
              .min(3, $t('page.system.user.usernameLength'))
              .max(32, $t('page.system.user.usernameLength')),
      show: () => !isEdit.value,
      triggerFields: ['username'],
    },
    fieldName: 'username',
    label: $t('page.system.user.username'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.passwordPlaceholder'),
      showPassword: true,
      type: 'password',
    },
    dependencies: {
      rules: () =>
        isEdit.value
          ? null
          : z
              .string()
              .min(1, $t('page.system.user.passwordRequired'))
              .min(6, $t('page.system.user.passwordLength'))
              .max(64, $t('page.system.user.passwordLength')),
      show: () => !isEdit.value,
      triggerFields: ['password'],
    },
    fieldName: 'password',
    label: $t('page.system.user.password'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.nicknamePlaceholder'),
    },
    fieldName: 'nickname',
    label: $t('page.system.user.nickname'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.avatarPlaceholder'),
    },
    fieldName: 'avatar',
    label: $t('page.system.user.avatar'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.emailPlaceholder'),
    },
    fieldName: 'email',
    label: $t('page.system.user.email'),
    rules: z
      .union([
        z.literal(''),
        z.string().email($t('page.system.user.emailInvalid')),
      ])
      .optional(),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.phonePlaceholder'),
    },
    fieldName: 'phone',
    label: $t('page.system.user.phone'),
  },
  {
    component: 'Select',
    componentProps: () => ({
      allowClear: true,
      class: 'w-full',
      collapseTags: true,
      multiple: true,
      options: roleOptions.value.map((role) => ({
        label: role.name,
        value: role.id,
      })),
      placeholder: $t('page.system.user.rolePlaceholder'),
    }),
    dependencies: {
      show: () => canListRoles.value,
      triggerFields: ['username'],
    },
    fieldName: 'roleIds',
    label: $t('page.system.user.role'),
  },
  {
    component: 'RadioGroup',
    componentProps: {
      buttonStyle: 'solid',
      options: [
        { label: $t('page.common.enabled'), value: 1 },
        { label: $t('page.common.disabled'), value: 0 },
      ],
      optionType: 'button',
    },
    defaultValue: 1,
    fieldName: 'status',
    label: $t('page.common.status'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.common.remarkOptional'),
      rows: 2,
      type: 'textarea',
    },
    fieldName: 'remark',
    label: $t('page.common.remark'),
  },
];

const breakpoints = useBreakpoints(breakpointsTailwind);
const isHorizontal = computed(() => breakpoints.greaterOrEqual('md').value);

const [Form, formApi] = useVbenForm({
  commonConfig: {
    colon: true,
    formItemClass: 'col-span-2 md:col-span-1',
  },
  schema,
  showDefaultActions: false,
  wrapperClass: 'grid-cols-2 gap-x-4',
});

const [Drawer, drawerApi] = useVbenDrawer({
  onConfirm: onSubmit,
  async onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<{
      isEdit?: boolean;
      roleOptions?: RoleApi.RoleItem[];
      user?: UserApi.UserItem;
    }>();
    roleOptions.value = data?.roleOptions ?? [];
    isEdit.value = Boolean(data?.isEdit && data?.user);
    formData.value = data?.user;
    formApi.resetForm();
    await nextTick();
    if (data?.user) {
      const user = data.user;
      formApi.setValues({
        avatar: user.avatar ?? '',
        email: user.email ?? '',
        nickname: user.nickname ?? '',
        password: '',
        phone: user.phone ?? '',
        remark: user.remark ?? '',
        roleIds: [...(user.roleIds ?? [])],
        status: user.status,
        username: user.username,
      });
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const roleIds = canListRoles.value
    ? (values.roleIds ?? [])
    : (formData.value?.roleIds ?? []);
  drawerApi.lock();
  try {
    if (isEdit.value && formData.value?.id) {
      await updateUserApi(formData.value.id, {
        avatar: String(values.avatar ?? '').trim(),
        email: String(values.email ?? '').trim(),
        nickname: String(values.nickname ?? '').trim(),
        phone: String(values.phone ?? '').trim(),
        remark: String(values.remark ?? '').trim(),
        roleIds,
        status: Number(values.status ?? 1),
      });
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createUserApi({
        avatar: String(values.avatar ?? '').trim(),
        email: String(values.email ?? '').trim(),
        nickname: String(values.nickname ?? '').trim(),
        password: String(values.password ?? ''),
        phone: String(values.phone ?? '').trim(),
        remark: String(values.remark ?? '').trim(),
        roleIds,
        status: Number(values.status ?? 1),
        username: String(values.username ?? '').trim(),
      });
      ElMessage.success($t('page.common.createSuccess'));
    }
    drawerApi.close();
    emit('success');
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}

const getDrawerTitle = computed(() =>
  isEdit.value
    ? $t('page.system.user.editUser')
    : $t('page.system.user.newUserTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-200" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
