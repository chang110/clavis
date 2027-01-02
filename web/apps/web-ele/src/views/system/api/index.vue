<!-- 约定
职责：系统接口管理页面（Vben 风格）：VxeGrid 搜索/分页表格 + 工具栏（同步接口/新增接口）+ 抽屉表单。
该改哪里：修改接口列表行为或同步回调时编辑本文件；列定义与表单 Schema 在 data.ts，抽屉在 modules/。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；接口路径必须以 /api/v1/ 开头；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { ApiApi } from '#/api/system/api';

import { ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { $t } from '@vben/locales';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { deleteApiApi, getApiListApi, syncApi } from '#/api/system/api';

import { useColumns, useGridFormSchema } from './data';
import Form from './modules/form.vue';

defineOptions({ name: 'SystemApi' });

const syncing = ref(false);

const [FormDrawer, formDrawerApi] = useVbenDrawer({
  connectedComponent: Form,
  destroyOnClose: true,
});

const [Grid, gridApi] = useVbenVxeGrid({
  formOptions: {
    schema: useGridFormSchema(),
    submitOnChange: true,
  },
  gridOptions: {
    columns: useColumns(onActionClick),
    height: 'auto',
    keepSource: true,
    proxyConfig: {
      ajax: {
        query: async ({ page }, formValues) => {
          const result = await getApiListApi({
            group: formValues.group?.trim() || undefined,
            keyword: formValues.keyword?.trim() || undefined,
            method: formValues.method || undefined,
            page: page.currentPage,
            pageSize: page.pageSize,
          });
          return { items: result.list, total: result.total };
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
      search: true,
      zoom: true,
    },
  } as VxeTableGridOptions,
});

function onRefresh() {
  gridApi.query();
}

function onActionClick({ code, row }: OnActionClickParams<ApiApi.ApiItem>) {
  switch (code) {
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

function onEdit(row: ApiApi.ApiItem) {
  formDrawerApi.setData({ api: row, isEdit: true }).open();
}

function onCreate() {
  formDrawerApi.setData({ isEdit: false }).open();
}

async function handleSync() {
  syncing.value = true;
  try {
    const result = await syncApi();
    const added = result?.added ?? 0;
    ElMessage.success($t('page.system.api.syncSuccess', { count: added }));
    onRefresh();
  } catch {
    // 请求层已提示
  } finally {
    syncing.value = false;
  }
}

async function onDelete(row: ApiApi.ApiItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.api.deleteConfirm', { name: row.name }),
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
    await deleteApiApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    onRefresh();
  } catch {
    // 请求层已提示
  }
}
</script>

<template>
  <Page auto-content-height>
    <FormDrawer @success="onRefresh" />
    <Grid>
      <template #toolbar-tools>
        <ElButton
          v-access:code="'system:api:sync'"
          :loading="syncing"
          @click="handleSync"
        >
          {{ $t('page.system.api.sync') }}
        </ElButton>
        <ElButton
          v-access:code="'system:api:create'"
          type="primary"
          @click="onCreate"
        >
          <Plus class="size-5" />
          {{ $t('page.system.api.newApi') }}
        </ElButton>
      </template>
    </Grid>
  </Page>
</template>
