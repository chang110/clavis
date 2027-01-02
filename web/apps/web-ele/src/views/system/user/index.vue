<!-- 约定
职责：系统用户管理页面（Vben 风格）：VxeGrid 搜索/分页表格 + 工具栏 + 抽屉表单与重置密码。
该改哪里：修改用户列表行为或操作回调时编辑本文件；列定义在 data.ts，表单位于 modules/。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；无 system:role:list 时不请求角色列表；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { RoleApi } from '#/api/system/role';
import type { UserApi } from '#/api/system/user';

import { ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { $t } from '@vben/locales';
import { useAccessStore } from '@vben/stores';

import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { getRoleListApi } from '#/api/system/role';
import {
  deleteUserApi,
  getUserApi,
  getUserListApi,
  updateUserStatusApi,
} from '#/api/system/user';

import { useColumns, useGridFormSchema } from './data';
import Form from './modules/form.vue';
import ResetForm from './modules/reset-form.vue';

defineOptions({ name: 'SystemUser' });

const accessStore = useAccessStore();
const roleOptions = ref<RoleApi.RoleItem[]>([]);

const [FormDrawer, formDrawerApi] = useVbenDrawer({
  connectedComponent: Form,
  destroyOnClose: true,
});

const [ResetDrawer, resetDrawerApi] = useVbenDrawer({
  connectedComponent: ResetForm,
  destroyOnClose: true,
});

const [Grid, gridApi] = useVbenVxeGrid({
  formOptions: {
    schema: useGridFormSchema(),
    submitOnChange: true,
  },
  gridOptions: {
    columns: useColumns(onActionClick, onStatusChange),
    height: 'auto',
    keepSource: true,
    proxyConfig: {
      ajax: {
        query: async ({ page }, formValues) => {
          const result = await getUserListApi({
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

async function loadRoles() {
  if (!accessStore.accessCodes.includes('system:role:list')) {
    roleOptions.value = [];
    return;
  }
  try {
    const result = await getRoleListApi({ page: 1, pageSize: 100 });
    roleOptions.value = result.list;
  } catch {
    roleOptions.value = [];
  }
}

void loadRoles();

function roleName(id: number) {
  return roleOptions.value.find((item) => item.id === id)?.name ?? String(id);
}

function onRefresh() {
  gridApi.query();
}

function onActionClick({ code, row }: OnActionClickParams<UserApi.UserItem>) {
  switch (code) {
    case 'delete': {
      onDelete(row);
      break;
    }
    case 'edit': {
      onEdit(row);
      break;
    }
    case 'reset': {
      resetDrawerApi.setData(row).open();
      break;
    }
    default: {
      break;
    }
  }
}

async function onEdit(row: UserApi.UserItem) {
  try {
    const detail = await getUserApi(row.id);
    formDrawerApi
      .setData({
        isEdit: true,
        roleOptions: roleOptions.value,
        user: detail,
      })
      .open();
  } catch {
    // 请求层已提示
  }
}

function onCreate() {
  formDrawerApi
    .setData({
      isEdit: false,
      roleOptions: roleOptions.value,
    })
    .open();
}

async function onStatusChange(newStatus: number, row: UserApi.UserItem) {
  try {
    await updateUserStatusApi(row.id, newStatus);
    ElMessage.success(
      newStatus === 1
        ? $t('page.system.user.statusEnabled')
        : $t('page.system.user.statusDisabled'),
    );
    return true;
  } catch {
    return false;
  }
}

async function onDelete(row: UserApi.UserItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.user.deleteConfirm', { name: row.username }),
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
    await deleteUserApi(row.id);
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
    <ResetDrawer />
    <Grid>
      <template #toolbar-tools>
        <ElButton
          v-access:code="'system:user:create'"
          type="primary"
          @click="onCreate"
        >
          <Plus class="size-5" />
          {{ $t('page.system.user.newUser') }}
        </ElButton>
      </template>
      <template #roles="{ row }">
        <span v-if="row.roleIds.length === 0">-</span>
        <ElTag
          v-for="roleId in row.roleIds"
          :key="roleId"
          class="mr-1"
          type="info"
        >
          {{ roleName(roleId) }}
        </ElTag>
      </template>
    </Grid>
  </Page>
</template>
