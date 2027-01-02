<!-- 约定
职责：系统菜单管理页面，支持按关键字/状态筛选、树形表格展示、菜单增删改与父级联动选择。
该改哪里：修改页面交互、表单字段或联动规则时编辑本文件；接口在 src/api/system/menu.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；父级只允许选择非按钮节点且编辑时排除自身及后代；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { MenuApi } from '#/api/system/menu';
import { $t } from '#/locales';

import { computed, onMounted, reactive, ref } from 'vue';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElRadioButton,
  ElRadioGroup,
  ElSelect,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
  ElTreeSelect,
} from 'element-plus';

import {
  createMenuApi,
  deleteMenuApi,
  getMenuApi,
  getMenuListApi,
  updateMenuApi,
} from '#/api/system/menu';

interface MenuForm {
  affixTab: number;
  component: string;
  forbiddenVisible: number;
  hidden: number;
  icon: string;
  keepAlive: number;
  name: string;
  orderNo: number;
  parentId: number;
  path: string;
  permission: string;
  redirect: string;
  status: number;
  type: MenuApi.MenuType;
}

interface ParentNode {
  children?: ParentNode[];
  id: number;
  name: string;
}

const TYPE_LABEL_KEYS: Record<MenuApi.MenuType, string> = {
  button: 'page.system.menu.typeButton',
  catalog: 'page.system.menu.typeCatalog',
  menu: 'page.system.menu.typeMenu',
};

const TYPE_TAG: Record<MenuApi.MenuType, 'danger' | 'info' | 'success' | 'warning'> = {
  button: 'info',
  catalog: 'warning',
  menu: 'success',
};

defineOptions({ name: 'SystemMenu' });

const loading = ref(false);
const menuOptions = ref<MenuApi.MenuItem[]>([]);
const tableKey = ref(0);

const query = reactive<{
  keyword: string;
  status: number | undefined;
}>({
  keyword: '',
  status: undefined,
});

function emptyForm(): MenuForm {
  return {
    affixTab: 0,
    component: '',
    forbiddenVisible: 0,
    hidden: 0,
    icon: '',
    keepAlive: 0,
    name: '',
    orderNo: 0,
    parentId: 0,
    path: '',
    permission: '',
    redirect: '',
    status: 1,
    type: 'menu',
  };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<MenuForm>(emptyForm());

function toParentNodes(items: MenuApi.MenuItem[], excludeId: number): ParentNode[] {
  const result: ParentNode[] = [];
  for (const item of items) {
    if (item.type === 'button') continue;
    if (excludeId !== 0 && item.id === excludeId) continue;
    const children = item.children ? toParentNodes(item.children, excludeId) : [];
    result.push({
      children: children.length > 0 ? children : undefined,
      id: item.id,
      name: item.name,
    });
  }
  return result;
}

const parentOptions = computed<ParentNode[]>(() => [
  {
    children: toParentNodes(menuOptions.value, editId.value),
    id: 0,
    name: $t('page.system.menu.topMenu'),
  },
]);

const rules = computed<FormRules>(() => ({
  name: [
    {
      message: $t('page.system.menu.nameRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 50,
      message: $t('page.system.menu.nameLength'),
      trigger: 'blur',
    },
  ],
  path: [
    {
      validator: (_rule, value, callback) => {
        if (form.type !== 'button' && !String(value ?? '').trim()) {
          callback(new Error($t('page.system.menu.pathRequired')));
          return;
        }
        callback();
      },
      trigger: 'blur',
    },
  ],
  permission: [
    {
      validator: (_rule, value, callback) => {
        if (form.type === 'button' && !String(value ?? '').trim()) {
          callback(new Error($t('page.system.menu.permissionRequired')));
          return;
        }
        callback();
      },
      trigger: 'blur',
    },
  ],
}));

function normalizeQuery() {
  return {
    keyword: query.keyword.trim() || undefined,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadMenus() {
  loading.value = true;
  try {
    menuOptions.value = await getMenuListApi(normalizeQuery());
    tableKey.value += 1;
  } catch {
    menuOptions.value = [];
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  loadMenus();
}

function handleReset() {
  query.keyword = '';
  query.status = undefined;
  loadMenus();
}

function openCreate(parent?: MenuApi.MenuItem) {
  isEdit.value = false;
  editId.value = 0;
  Object.assign(form, emptyForm());
  if (parent) {
    form.parentId = parent.id;
    form.type = parent.type === 'menu' ? 'button' : 'menu';
  } else {
    form.parentId = 0;
    form.type = 'menu';
  }
  dialogVisible.value = true;
}

async function openEdit(row: MenuApi.MenuItem) {
  try {
    const detail = await getMenuApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    Object.assign(form, {
      affixTab: detail.affixTab,
      component: detail.component,
      forbiddenVisible: detail.forbiddenVisible,
      hidden: detail.hidden,
      icon: detail.icon,
      keepAlive: detail.keepAlive,
      name: detail.name,
      orderNo: detail.orderNo,
      parentId: detail.parentId,
      path: detail.path,
      permission: detail.permission,
      redirect: detail.redirect,
      status: detail.status,
      type: detail.type,
    });
    dialogVisible.value = true;
  } catch {
    // 请求层已提示
  }
}

async function submitForm() {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;
  submitting.value = true;
  try {
    const isButton = form.type === 'button';
    const payload: MenuApi.MenuSaveParams = {
      affixTab: form.type === 'menu' ? (form.affixTab ? 1 : 0) : 0,
      component: isButton ? '' : form.component.trim(),
      forbiddenVisible: form.forbiddenVisible ? 1 : 0,
      hidden: isButton ? 0 : form.hidden ? 1 : 0,
      icon: isButton ? '' : form.icon.trim(),
      keepAlive: form.type === 'menu' ? (form.keepAlive ? 1 : 0) : 0,
      name: form.name.trim(),
      orderNo: form.orderNo,
      parentId: form.parentId,
      path: isButton ? '' : form.path.trim(),
      permission: isButton ? form.permission.trim() : '',
      redirect: form.type === 'catalog' ? form.redirect.trim() : '',
      status: form.status,
      type: form.type,
    };
    if (isEdit.value) {
      await updateMenuApi(editId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createMenuApi(payload);
      ElMessage.success($t('page.common.createSuccess'));
    }
    dialogVisible.value = false;
    await loadMenus();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(row: MenuApi.MenuItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.menu.deleteConfirm', { name: row.name }),
      $t('page.common.tip'),
      {
        cancelButtonText: $t('page.common.cancel'),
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
    await loadMenus();
  } catch {
    // 请求层已提示（含存在子菜单提示）
  }
}

onMounted(() => {
  loadMenus();
});
</script>

<template>
  <div class="menu-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          :placeholder="$t('page.system.menu.searchPlaceholder')"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.status"
          class="search-item"
          clearable
          :placeholder="$t('page.common.allStatus')"
        >
          <ElOption :label="$t('page.common.enabled')" :value="1" />
          <ElOption :label="$t('page.common.disabled')" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleSearch">{{ $t('page.common.query') }}</ElButton>
        <ElButton @click="handleReset">{{ $t('page.common.reset') }}</ElButton>
        <div class="search-spacer"></div>
        <ElButton v-access:code="'system:menu:create'" type="primary" @click="openCreate()">
          {{ $t('page.system.menu.newMenu') }}
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable
        :key="tableKey"
        v-loading="loading"
        :data="menuOptions"
        :tree-props="{ children: 'children' }"
        border
        default-expand-all
        row-key="id"
      >
        <ElTableColumn :label="$t('page.system.menu.name')" min-width="180" prop="name" />
        <ElTableColumn :label="$t('page.system.menu.type')" min-width="80">
          <template #default="{ row }">
            <ElTag :type="TYPE_TAG[row.type as MenuApi.MenuType]">
              {{ $t(TYPE_LABEL_KEYS[row.type as MenuApi.MenuType]) }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.system.menu.icon')" min-width="120" prop="icon" />
        <ElTableColumn :label="$t('page.system.menu.component')" min-width="160" prop="component" />
        <ElTableColumn :label="$t('page.system.menu.permission')" min-width="180" prop="permission" />
        <ElTableColumn :label="$t('page.system.menu.path')" min-width="130" prop="path" />
        <ElTableColumn :label="$t('page.common.sort')" min-width="70" prop="orderNo" />
        <ElTableColumn :label="$t('page.common.status')" min-width="80">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn fixed="right" :label="$t('page.common.actions')" width="240">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:menu:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                {{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-if="row.type !== 'button'"
                v-access:code="'system:menu:create'"
                link
                type="primary"
                @click="openCreate(row)"
              >
                {{ $t('page.system.menu.newSub') }}
              </ElButton>
              <ElButton
                v-access:code="'system:menu:delete'"
                link
                type="danger"
                @click="handleDelete(row)"
              >
                {{ $t('page.common.delete') }}
              </ElButton>
            </div>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit
        ? $t('page.system.menu.editMenu')
        : $t('page.system.menu.newMenuTitle')"
      destroy-on-close
      width="600px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="96px">
        <ElFormItem :label="$t('page.system.menu.parent')" prop="parentId">
          <ElTreeSelect
            v-model="form.parentId"
            :data="parentOptions"
            :props="{ children: 'children', label: 'name' }"
            check-strictly
            node-key="id"
            :placeholder="$t('page.system.menu.parentPlaceholder')"
            style="width: 100%"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.menu.menuType')" prop="type">
          <ElRadioGroup v-model="form.type">
            <ElRadioButton value="catalog">{{ $t('page.system.menu.typeCatalog') }}</ElRadioButton>
            <ElRadioButton value="menu">{{ $t('page.system.menu.typeMenu') }}</ElRadioButton>
            <ElRadioButton value="button">{{ $t('page.system.menu.typeButton') }}</ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem :label="$t('page.system.menu.name')" prop="name">
          <ElInput v-model="form.name" maxlength="50" :placeholder="$t('page.system.menu.namePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.sort')" prop="orderNo">
          <ElInputNumber v-model="form.orderNo" :min="0" :step="1" controls-position="right" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.status')" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
            :active-text="$t('page.common.enabled')"
            :inactive-text="$t('page.common.disabled')"
          />
        </ElFormItem>

        <template v-if="form.type !== 'button'">
          <ElFormItem :label="$t('page.system.menu.path')" prop="path">
            <ElInput v-model="form.path" :placeholder="$t('page.system.menu.pathPlaceholder')" />
          </ElFormItem>
          <ElFormItem :label="$t('page.system.menu.component')" prop="component">
            <ElInput v-model="form.component" :placeholder="$t('page.system.menu.componentPlaceholder')" />
          </ElFormItem>
          <ElFormItem v-if="form.type === 'catalog'" :label="$t('page.system.menu.redirect')" prop="redirect">
            <ElInput v-model="form.redirect" :placeholder="$t('page.system.menu.pathPlaceholder')" />
          </ElFormItem>
          <ElFormItem :label="$t('page.system.menu.icon')" prop="icon">
            <ElInput v-model="form.icon" :placeholder="$t('page.system.menu.iconPlaceholder')" />
          </ElFormItem>
          <ElFormItem :label="$t('page.system.menu.hidden')" prop="hidden">
            <ElSwitch
              v-model="form.hidden"
              :active-value="1"
              :inactive-value="0"
              :active-text="$t('page.system.menu.hiddenTrue')"
              :inactive-text="$t('page.system.menu.hiddenFalse')"
            />
          </ElFormItem>
        </template>

        <template v-if="form.type === 'menu'">
          <ElFormItem :label="$t('page.system.menu.keepAlive')" prop="keepAlive">
            <ElSwitch
              v-model="form.keepAlive"
              :active-value="1"
              :inactive-value="0"
              :active-text="$t('page.system.menu.keepAliveTrue')"
              :inactive-text="$t('page.system.menu.keepAliveFalse')"
            />
          </ElFormItem>
          <ElFormItem :label="$t('page.system.menu.affixTab')" prop="affixTab">
            <ElSwitch
              v-model="form.affixTab"
              :active-value="1"
              :inactive-value="0"
              :active-text="$t('page.system.menu.affixTabTrue')"
              :inactive-text="$t('page.system.menu.affixTabFalse')"
            />
          </ElFormItem>
        </template>

        <ElFormItem v-if="form.type === 'button'" :label="$t('page.system.menu.permission')" prop="permission">
          <ElInput v-model="form.permission" :placeholder="$t('page.system.menu.permissionPlaceholder')" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="submitting" type="primary" @click="submitForm">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.menu-page {
  padding: 16px;
}

.search-card {
  margin-bottom: 16px;
}

.search-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
}

.search-item {
  width: 240px;
}

.search-spacer {
  flex: 1;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
