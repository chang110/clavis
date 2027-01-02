<!-- 约定
职责：菜单新增/编辑抽屉表单（VbenForm + useVbenDrawer），字段联动显隐与校验与后端约定一致。
该改哪里：调整菜单表单字段、校验或联动规则时编辑本文件；接口在 src/api/system/menu.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；父级只允许选择非按钮节点且编辑时排除自身及后代。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { MenuApi } from '#/api/system/menu';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import {
  createMenuApi,
  getMenuListApi,
  updateMenuApi,
} from '#/api/system/menu';

defineOptions({ name: 'SystemMenuForm' });

interface ParentNode {
  children?: ParentNode[];
  id: number;
  name: string;
}

const emit = defineEmits<{ success: [] }>();

const formData = ref<MenuApi.MenuItem>();
const editingId = ref(0);

async function loadParentOptions(): Promise<ParentNode[]> {
  const list = await getMenuListApi();
  const toNodes = (items: MenuApi.MenuItem[]): ParentNode[] => {
    const nodes: ParentNode[] = [];
    for (const item of items) {
      if (item.type === 'button') continue;
      if (editingId.value !== 0 && item.id === editingId.value) continue;
      const children = item.children ? toNodes(item.children) : [];
      nodes.push({
        children: children.length > 0 ? children : undefined,
        id: item.id,
        name: item.name,
      });
    }
    return nodes;
  };
  return [
    {
      children: toNodes(list),
      id: 0,
      name: $t('page.system.menu.topMenu'),
    },
  ];
}

const schema: VbenFormSchema[] = [
  {
    component: 'RadioGroup',
    componentProps: {
      buttonStyle: 'solid',
      options: [
        { label: $t('page.system.menu.typeCatalog'), value: 'catalog' },
        { label: $t('page.system.menu.typeMenu'), value: 'menu' },
        { label: $t('page.system.menu.typeButton'), value: 'button' },
      ],
      optionType: 'button',
    },
    defaultValue: 'menu',
    fieldName: 'type',
    formItemClass: 'col-span-2 md:col-span-2',
    label: $t('page.system.menu.menuType'),
  },
  {
    component: 'ApiTreeSelect',
    componentProps: {
      api: loadParentOptions,
      checkStrictly: true,
      childrenField: 'children',
      class: 'w-full',
      defaultExpandAll: true,
      labelField: 'name',
      showSearch: true,
      valueField: 'id',
    },
    defaultValue: 0,
    fieldName: 'parentId',
    label: $t('page.system.menu.parent'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.menu.namePlaceholder'),
    },
    fieldName: 'name',
    label: $t('page.system.menu.name'),
    rules: z
      .string()
      .min(1, $t('page.system.menu.nameRequired'))
      .max(50, $t('page.system.menu.nameLength')),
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
    fieldName: 'orderNo',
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
      placeholder: $t('page.system.menu.pathPlaceholder'),
    },
    dependencies: {
      rules: (values) =>
        values.type !== 'button'
          ? z.string().min(1, $t('page.system.menu.pathRequired'))
          : null,
      show: (values) => values.type !== 'button',
      triggerFields: ['type'],
    },
    fieldName: 'path',
    label: $t('page.system.menu.path'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.menu.componentPlaceholder'),
    },
    dependencies: {
      show: (values) => values.type !== 'button',
      triggerFields: ['type'],
    },
    fieldName: 'component',
    label: $t('page.system.menu.columnComponent'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.menu.redirectPlaceholder'),
    },
    dependencies: {
      show: (values) => values.type === 'catalog',
      triggerFields: ['type'],
    },
    fieldName: 'redirect',
    label: $t('page.system.menu.redirect'),
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.menu.iconPlaceholder'),
    },
    dependencies: {
      show: (values) => values.type !== 'button',
      triggerFields: ['type'],
    },
    fieldName: 'icon',
    label: $t('page.system.menu.icon'),
  },
  {
    component: 'Checkbox',
    dependencies: {
      show: (values) => values.type !== 'button',
      triggerFields: ['type'],
    },
    fieldName: 'hidden',
    renderComponentContent() {
      return {
        default: () => $t('page.system.menu.hidden'),
      };
    },
  },
  {
    component: 'Checkbox',
    dependencies: {
      show: (values) => values.type === 'menu',
      triggerFields: ['type'],
    },
    fieldName: 'keepAlive',
    renderComponentContent() {
      return {
        default: () => $t('page.system.menu.keepAlive'),
      };
    },
  },
  {
    component: 'Checkbox',
    dependencies: {
      show: (values) => values.type === 'menu',
      triggerFields: ['type'],
    },
    fieldName: 'affixTab',
    renderComponentContent() {
      return {
        default: () => $t('page.system.menu.affixTab'),
      };
    },
  },
  {
    component: 'Input',
    componentProps: {
      class: 'w-full',
      placeholder: $t('page.system.menu.permissionPlaceholder'),
    },
    dependencies: {
      rules: (values) =>
        values.type === 'button'
          ? z.string().min(1, $t('page.system.menu.permissionRequired'))
          : null,
      show: (values) => values.type === 'button',
      triggerFields: ['type'],
    },
    fieldName: 'permission',
    label: $t('page.system.menu.permission'),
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
  onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<
      Partial<MenuApi.MenuItem> & { parentId?: number; type?: MenuApi.MenuType }
    >();
    if (data?.id) {
      formData.value = data as MenuApi.MenuItem;
      editingId.value = data.id;
      formApi.setValues({
        affixTab: data.affixTab === 1,
        component: data.component ?? '',
        hidden: data.hidden === 1,
        icon: data.icon ?? '',
        keepAlive: data.keepAlive === 1,
        name: data.name ?? '',
        orderNo: data.orderNo ?? 0,
        parentId: data.parentId ?? 0,
        path: data.path ?? '',
        permission: data.permission ?? '',
        redirect: data.redirect ?? '',
        status: data.status ?? 1,
        type: data.type ?? 'menu',
      });
    } else {
      formData.value = undefined;
      editingId.value = 0;
      formApi.resetForm();
      if (data?.parentId || data?.type) {
        formApi.setValues({
          ...(data.parentId ? { parentId: data.parentId } : {}),
          ...(data.type ? { type: data.type } : {}),
        });
      }
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const isButton = values.type === 'button';
  const payload: MenuApi.MenuSaveParams = {
    affixTab: values.type === 'menu' ? (values.affixTab ? 1 : 0) : 0,
    component: isButton ? '' : String(values.component ?? '').trim(),
    forbiddenVisible: formData.value?.forbiddenVisible ?? 0,
    hidden: isButton ? 0 : values.hidden ? 1 : 0,
    icon: isButton ? '' : String(values.icon ?? '').trim(),
    keepAlive: values.type === 'menu' ? (values.keepAlive ? 1 : 0) : 0,
    name: String(values.name ?? '').trim(),
    orderNo: Number(values.orderNo ?? 0),
    parentId: Number(values.parentId ?? 0),
    path: isButton ? '' : String(values.path ?? '').trim(),
    permission: isButton ? String(values.permission ?? '').trim() : '',
    redirect:
      values.type === 'catalog' ? String(values.redirect ?? '').trim() : '',
    status: Number(values.status ?? 1),
    type: values.type,
  };
  drawerApi.lock();
  try {
    if (formData.value?.id) {
      await updateMenuApi(formData.value.id, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createMenuApi(payload);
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
  formData.value?.id
    ? $t('page.system.menu.editMenu')
    : $t('page.system.menu.newMenuTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-200" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
