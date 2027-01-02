<!-- 约定
职责：角色新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：调整角色表单字段或校验时编辑本文件；接口在 src/api/system/role.ts。
禁止事项：不要在前端绕过后端校验；内置角色编码不可修改；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { RoleApi } from '#/api/system/role';

import { computed, nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import { createRoleApi, updateRoleApi } from '#/api/system/role';

import { isBuiltinRole } from '../data';

defineOptions({ name: 'SystemRoleForm' });

const emit = defineEmits<{ success: [] }>();

const isEdit = ref(false);
const editCode = ref('');
const roleId = ref(0);

const schema: VbenFormSchema[] = [
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.role.codePlaceholder'),
    },
    fieldName: 'code',
    label: $t('page.system.role.code'),
    rules: z
      .string()
      .min(1, $t('page.system.role.codeRequired'))
      .min(2, $t('page.system.role.codeLength'))
      .max(50, $t('page.system.role.codeLength')),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.role.namePlaceholder'),
    },
    fieldName: 'name',
    label: $t('page.system.role.name'),
    rules: z
      .string()
      .min(1, $t('page.system.role.nameRequired'))
      .max(50, $t('page.system.role.nameLength')),
  },
  {
    component: 'InputNumber',
    componentProps: {
      class: 'w-full',
      controlsPosition: 'right',
      min: 0,
      step: 1,
    },
    defaultValue: 0,
    fieldName: 'sort',
    label: $t('page.common.sort'),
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
    const data = drawerApi.getData<{ isEdit?: boolean; role?: RoleApi.RoleItem }>();
    isEdit.value = Boolean(data?.isEdit && data?.role);
    editCode.value = data?.role?.code ?? '';
    roleId.value = data?.role?.id ?? 0;
    formApi.resetForm();
    await nextTick();
    formApi.updateSchema([
      {
        componentProps: {
          disabled: isEdit.value && isBuiltinRole(editCode.value),
        },
        fieldName: 'code',
      },
    ]);
    if (data?.role) {
      formApi.setValues({
        code: data.role.code,
        name: data.role.name,
        remark: data.role.remark ?? '',
        sort: data.role.sort ?? 0,
        status: data.role.status,
      });
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const payload: RoleApi.SaveParams = {
    code: String(values.code ?? '').trim(),
    name: String(values.name ?? '').trim(),
    remark: String(values.remark ?? '').trim(),
    sort: Number(values.sort ?? 0),
    status: Number(values.status ?? 1),
  };
  drawerApi.lock();
  try {
    if (isEdit.value && roleId.value) {
      await updateRoleApi(roleId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createRoleApi(payload);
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
    ? $t('page.system.role.editRole')
    : $t('page.system.role.newRoleTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-150" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
