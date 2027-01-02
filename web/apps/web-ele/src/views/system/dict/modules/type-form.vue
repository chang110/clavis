<!-- 约定
职责：字典类型新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：调整字典类型表单字段或校验时编辑本文件；接口在 src/api/system/dict.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据。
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
  createDictTypeApi,
  updateDictTypeApi,
} from '#/api/system/dict';

import { useTypeFormSchema } from '../data';

defineOptions({ name: 'SystemDictTypeForm' });

const emit = defineEmits<{ success: [id?: number] }>();

const isEdit = ref(false);
const typeId = ref(0);

const schema = useTypeFormSchema().map((item) => {
  if (item.fieldName === 'code') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.dict.typeCodeRequired'))
        .max(50, $t('page.system.dict.typeCodeLength')),
    };
  }
  if (item.fieldName === 'name') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.system.dict.typeNameRequired'))
        .max(50, $t('page.system.dict.typeNameLength')),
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
      isEdit?: boolean;
      type?: DictApi.DictTypeItem;
    }>();
    isEdit.value = Boolean(data?.isEdit && data?.type);
    typeId.value = data?.type?.id ?? 0;
    formApi.resetForm();
    await nextTick();
    if (data?.type) {
      formApi.setValues({
        code: data.type.code,
        name: data.type.name,
        remark: data.type.remark ?? '',
        status: data.type.status,
      });
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const payload: DictApi.TypeSaveParams = {
    code: String(values.code ?? '').trim(),
    name: String(values.name ?? '').trim(),
    remark: String(values.remark ?? '').trim(),
    status: Number(values.status ?? 1),
  };
  drawerApi.lock();
  try {
    let savedId = typeId.value;
    if (isEdit.value && typeId.value) {
      const updated = await updateDictTypeApi(typeId.value, payload);
      savedId = updated.id;
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      const created = await createDictTypeApi(payload);
      savedId = created.id;
      ElMessage.success($t('page.common.createSuccess'));
    }
    drawerApi.close();
    emit('success', savedId);
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}

const getDrawerTitle = computed(() =>
  isEdit.value
    ? $t('page.system.dict.editType')
    : $t('page.system.dict.newTypeTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-150" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
