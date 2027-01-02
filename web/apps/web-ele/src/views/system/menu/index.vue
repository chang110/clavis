<!-- 约定
职责：系统菜单管理页面（Vben 风格）：Page + VxeGrid 树形表格 + 工具栏 + 抽屉表单。
该改哪里：修改菜单列表行为、工具栏或操作回调时编辑本文件；列定义在 data.ts，抽屉表单在 modules/form.vue。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；不要在页面内重复注册 vxe 渲染器；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { MenuApi } from '#/api/system/menu';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { IconifyIcon, Plus } from '@vben/icons';
import { $t } from '@vben/locales';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { deleteMenuApi, getMenuListApi } from '#/api/system/menu';

import { useColumns } from './data';
import Form from './modules/form.vue';

defineOptions({ name: 'SystemMenu' });

const [FormDrawer, formDrawerApi] = useVbenDrawer({
  connectedComponent: Form,
  destroyOnClose: true,
});

const [Grid, gridApi] = useVbenVxeGrid({
  gridOptions: {
    columns: useColumns(onActionClick),
    height: 'auto',
    keepSource: true,
    pagerConfig: {
      enabled: false,
    },
    proxyConfig: {
      ajax: {
        query: async () => {
          return await getMenuListApi();
        },
      },
    },
    rowConfig: {
      keyField: 'id',
    },
    toolbarConfig: {
      custom: true,
      export: false,
      refresh: true,
      zoom: true,
    },
    treeConfig: {
      parentField: 'parentId',
      rowField: 'id',
      transform: false,
    },
  } as VxeTableGridOptions,
});

function onActionClick({ code, row }: OnActionClickParams<MenuApi.MenuItem>) {
  switch (code) {
    case 'append': {
      onAppend(row);
      break;
    }
    case 'delete': {
      onDelete(row);
      break;
    }
    case 'edit': {
      onEdit(row);
      break;
    }
    default: {
      break;
    }
  }
}

function onRefresh() {
  gridApi.query();
}

function onEdit(row: MenuApi.MenuItem) {
  formDrawerApi.setData(row).open();
}

function onCreate() {
  formDrawerApi.setData({}).open();
}

function onAppend(row: MenuApi.MenuItem) {
  formDrawerApi
    .setData({
      parentId: row.id,
      type: row.type === 'menu' ? 'button' : 'menu',
    })
    .open();
}

async function onDelete(row: MenuApi.MenuItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.menu.deleteConfirm', { name: row.name }),
      $t('page.common.tip'),
      {
        cancelButtonText: $t('page.common.cancel'),
        confirmButtonClass: 'el-button--danger',
        confirmButtonText: $t('page.common.delete'),
        type: 'warning',
      },
    );
  } catch {
    return;
  }
  try {
    await deleteMenuApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    onRefresh();
  } catch {
    // 请求层已提示（含存在子菜单提示）
  }
}

function menuIcon(row: MenuApi.MenuItem): string {
  if (row.type === 'button') return 'lucide:mouse-pointer-click';
  if (row.icon) return row.icon;
  return row.type === 'catalog' ? 'lucide:folder' : 'lucide:file-text';
}
</script>

<template>
  <Page auto-content-height>
    <FormDrawer @success="onRefresh" />
    <Grid>
      <template #toolbar-tools>
        <ElButton
          v-access:code="'system:menu:create'"
          type="primary"
          @click="onCreate"
        >
          <Plus class="size-5" />
          {{ $t('page.system.menu.newMenu') }}
        </ElButton>
      </template>
      <template #title="{ row }">
        <div class="flex w-full items-center gap-1">
          <div class="size-5 shrink-0">
            <IconifyIcon
              aria-hidden="true"
              class="size-full"
              :icon="menuIcon(row)"
            />
          </div>
          <span class="flex-auto truncate">{{ row.name }}</span>
        </div>
      </template>
    </Grid>
  </Page>
</template>
