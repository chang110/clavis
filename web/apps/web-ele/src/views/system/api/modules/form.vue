<!-- 约定
职责：接口新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：修改接口表单字段或校验时编辑本文件；接口在 src/api/system/api.ts。
禁止事项：不要在前端绕过后端校验；接口路径必须以 /api/v1/ 开头；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { ApiApi } from '#/api/system/api';

import { computed, nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import { createApiApi, updateApiApi } from '#/api/system/api';

import { useFormSchema } from '../data';

defineOptions({ name: 'SystemApiForm' });

const emit = defineEmits<{ success: [] }>();

const isEdit = ref(false);
const apiId = ref(0);

const schema = useFormSchema().map((item) => {
  if (item.fieldName === 'path') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.api.pathRequired'))
        .refine(
          (value) => value.startsWith('/api/v1/'),
          $t('page.system.api.pathInvalid'),
        ),
    };
  }
  if (item.fieldName === 'name') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.api.nameRequired'))
        .max(100, $t('page.system.api.nameLength')),
    };
  }
  return item;
});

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
    const data = drawerApi.getData<{ api?: ApiApi.ApiItem; isEdit?: boolean }>();
    isEdit.value = Boolean(data?.isEdit && data?.api);
    apiId.value = data?.api?.id ?? 0;
    formApi.resetForm();
    await nextTick();
    if (data?.api) {
      formApi.setValues({
        group: data.api.group ?? '',
        method: data.api.method?.toUpperCase() ?? 'GET',
        name: data.api.name ?? '',
        path: data.api.path ?? '',
        remark: data.api.remark ?? '',
      });
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const payload: ApiApi.ApiSaveParams = {
    group: String(values.group ?? '').trim(),
    method: String(values.method ?? 'GET'),
    name: String(values.name ?? '').trim(),
    path: String(values.path ?? '').trim(),
    remark: String(values.remark ?? '').trim(),
  };
  drawerApi.lock();
  try {
    if (isEdit.value && apiId.value) {
      await updateApiApi(apiId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createApiApi(payload);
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
    ? $t('page.system.api.editApi')
    : $t('page.system.api.newApiTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-150" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
