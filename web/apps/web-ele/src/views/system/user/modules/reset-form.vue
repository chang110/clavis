<!-- 约定
职责：重置用户密码抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：修改重置密码字段或校验时编辑本文件；接口在 src/api/system/user.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { UserApi } from '#/api/system/user';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import { resetUserPasswordApi } from '#/api/system/user';

defineOptions({ name: 'SystemUserResetForm' });

const emit = defineEmits<{ success: [] }>();

const target = ref<UserApi.UserItem>();

const schema: VbenFormSchema[] = [
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.user.newPasswordPlaceholder'),
      showPassword: true,
      type: 'password',
    },
    fieldName: 'password',
    label: $t('page.system.user.newPassword'),
    rules: z
      .string()
      .min(1, $t('page.system.user.newPasswordRequired'))
      .min(6, $t('page.system.user.passwordLength'))
      .max(64, $t('page.system.user.passwordLength')),
  },
];

const [Form, formApi] = useVbenForm({
  commonConfig: {
    colon: true,
  },
  schema,
  showDefaultActions: false,
});

const [Drawer, drawerApi] = useVbenDrawer({
  onConfirm: onSubmit,
  onOpenChange(isOpen) {
    if (!isOpen) return;
    target.value = drawerApi.getData<UserApi.UserItem>();
    formApi.resetForm();
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid || !target.value) return;
  const values = await formApi.getValues();
  drawerApi.lock();
  try {
    await resetUserPasswordApi(target.value.id, String(values.password ?? ''));
    ElMessage.success($t('page.system.user.resetSuccess'));
    drawerApi.close();
    emit('success');
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}

const getDrawerTitle = computed(() => $t('page.system.user.resetTitle'));
</script>

<template>
  <Drawer class="w-full max-w-150" :title="getDrawerTitle">
    <Form class="mx-4" />
  </Drawer>
</template>
