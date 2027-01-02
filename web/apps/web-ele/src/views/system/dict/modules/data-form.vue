<!-- 约定
职责：字典数据新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：调整字典数据表单字段或校验时编辑本文件；接口在 src/api/system/dict.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；类型编码不可修改。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { DictApi } from '#/api/system/dict';

import { computed, nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import {
  createDictDataApi,
  updateDictDataApi,
} from '#/api/system/dict';

import { useDataFormSchema } from '../data';

defineOptions({ name: 'SystemDictDataForm' });

const emit = defineEmits<{ success: [] }>();

const isEdit = ref(false);
const dataId = ref(0);
const typeCode = ref('');

const schema = useDataFormSchema().map((item) => {
  if (item.fieldName === 'label') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.dict.labelRequired'))
        .max(100, $t('page.system.dict.labelLength')),
    };
  }
  if (item.fieldName === 'value') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.dict.valueRequired'))
        .max(100, $t('page.system.dict.valueLength')),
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
    const data = drawerApi.getData<{
      data?: DictApi.DictDataItem;
      isEdit?: boolean;
      typeCode?: string;
    }>();
    isEdit.value = Boolean(data?.isEdit && data?.data);
    dataId.value = data?.data?.id ?? 0;
    typeCode.value = data?.typeCode ?? data?.data?.typeCode ?? '';
    formApi.resetForm();
    await nextTick();
    formApi.setValues({
      typeCode: typeCode.value,
      ...(data?.data
        ? {
            label: data.data.label ?? '',
            remark: data.data.remark ?? '',
            sort: data.data.sort ?? 0,
            status: data.data.status,
            value: data.data.value ?? '',
          }
        : {}),
    });
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const payload: DictApi.DataSaveParams = {
    label: String(values.label ?? '').trim(),
    remark: String(values.remark ?? '').trim(),
    sort: Number(values.sort ?? 0),
    status: Number(values.status ?? 1),
    typeCode: typeCode.value,
    value: String(values.value ?? '').trim(),
  };
  drawerApi.lock();
  try {
    if (isEdit.value && dataId.value) {
      await updateDictDataApi(dataId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createDictDataApi(payload);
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
    ? $t('page.system.dict.editData')
    : $t('page.system.dict.newDataTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-150" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
