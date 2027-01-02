<!-- 约定
职责：系统角色管理页面（Vben 风格）：VxeGrid 搜索/分页表格 + 工具栏 + 抽屉表单、分配菜单与分配接口。
该改哪里：修改角色列表行为或操作回调时编辑本文件；列定义在 data.ts，抽屉组件位于 modules/。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；内置角色不可删除；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { RoleApi } from '#/api/system/role';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { $t } from '@vben/locales';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { deleteRoleApi, getRoleListApi } from '#/api/system/role';

import { useColumns, useGridFormSchema } from './data';
import ApiAssign from './modules/api-assign.vue';
import Form from './modules/form.vue';
import MenuAssign from './modules/menu-assign.vue';

defineOptions({ name: 'SystemRole' });

const [FormDrawer, formDrawerApi] = useVbenDrawer({
  connectedComponent: Form,
  destroyOnClose: true,
});

const [MenuDrawer, menuDrawerApi] = useVbenDrawer({
  connectedComponent: MenuAssign,
  destroyOnClose: true,
});

const [ApiDrawer, apiDrawerApi] = useVbenDrawer({
  connectedComponent: ApiAssign,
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
          const result = await getRoleListApi({
            keyword: formValues.keyword?.trim() || undefined,
            page: page.currentPage,
            pageSize: page.pageSize,
            status:
              typeof formValues.status === 'number'
                ? formValues.status
                : undefined,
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

function onActionClick({ code, row }: OnActionClickParams<RoleApi.RoleItem>) {
  switch (code) {
    case 'assignApis': {
      apiDrawerApi.setData(row).open();
      break;
    }
    case 'assignMenus': {
      menuDrawerApi.setData(row).open();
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

function onEdit(row: RoleApi.RoleItem) {
  formDrawerApi.setData({ isEdit: true, role: row }).open();
}

function onCreate() {
  formDrawerApi.setData({ isEdit: false }).open();
}

async function onDelete(row: RoleApi.RoleItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.role.deleteConfirm', { name: row.name }),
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
    await deleteRoleApi(row.id);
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
    <MenuDrawer />
    <ApiDrawer />
    <Grid>
      <template #toolbar-tools>
        <ElButton
          v-access:code="'system:role:create'"
          type="primary"
          @click="onCreate"
        >
          <Plus class="size-5" />
          {{ $t('page.system.role.newRole') }}
        </ElButton>
      </template>
    </Grid>
  </Page>
</template>
