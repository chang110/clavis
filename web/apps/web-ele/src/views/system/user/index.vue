<!-- 约定
职责：系统用户管理页面，支持搜索分页、新增/编辑、重置密码、启用禁用与删除。
该改哪里：修改页面字段或交互时编辑本文件；接口在 src/api/system/user.ts，角色选项来自 src/api/system/role.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；按钮权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { RoleApi } from '#/api/system/role';
import type { UserApi } from '#/api/system/user';
import { $t } from '#/locales';

import { computed, onMounted, reactive, ref } from 'vue';

import { useAccessStore } from '@vben/stores';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import { getRoleListApi } from '#/api/system/role';
import {
  createUserApi,
  deleteUserApi,
  getUserApi,
  getUserListApi,
  resetUserPasswordApi,
  updateUserApi,
  updateUserStatusApi,
} from '#/api/system/user';

interface UserForm {
  avatar: string;
  email: string;
  nickname: string;
  password: string;
  phone: string;
  remark: string;
  roleIds: number[];
  status: number;
  username: string;
}

defineOptions({ name: 'SystemUser' });

const loading = ref(false);
const users = ref<UserApi.UserItem[]>([]);
const total = ref(0);
const roleOptions = ref<RoleApi.RoleItem[]>([]);
const accessStore = useAccessStore();

const query = reactive<{
  keyword: string;
  page: number;
  pageSize: number;
  status: number | undefined;
}>({
  keyword: '',
  page: 1,
  pageSize: 20,
  status: undefined,
});

function emptyForm(): UserForm {
  return {
    avatar: '',
    email: '',
    nickname: '',
    password: '',
    phone: '',
    remark: '',
    roleIds: [],
    status: 1,
    username: '',
  };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const editUsername = ref('');
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<UserForm>(emptyForm());

const rules = computed<FormRules>(() => ({
  username: [
    {
      message: $t('page.system.user.usernameRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 32,
      message: $t('page.system.user.usernameLength'),
      min: 3,
      trigger: 'blur',
    },
  ],
  password: [
    {
      message: $t('page.system.user.passwordRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 64,
      message: $t('page.system.user.passwordLength'),
      min: 6,
      trigger: 'blur',
    },
  ],
  email: [
    {
      message: $t('page.system.user.emailInvalid'),
      trigger: 'blur',
      type: 'email',
    },
  ],
}));

const resetVisible = ref(false);
const resetTarget = ref<null | UserApi.UserItem>(null);
const resetSubmitting = ref(false);
const resetFormRef = ref<FormInstance>();
const resetForm = reactive({ password: '' });
const resetRules = computed<FormRules>(() => ({
  password: [
    {
      message: $t('page.system.user.newPasswordRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 64,
      message: $t('page.system.user.passwordLength'),
      min: 6,
      trigger: 'blur',
    },
  ],
}));

function normalizeQuery() {
  return {
    keyword: query.keyword.trim() || undefined,
    page: query.page,
    pageSize: query.pageSize,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadUsers() {
  loading.value = true;
  try {
    const result = await getUserListApi(normalizeQuery());
    users.value = result.list;
    total.value = result.total;
  } catch {
    users.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadRoles() {
  // 只读用户没有角色列表权限时跳过请求，避免页面加载就产生 403；角色列回退显示角色 ID。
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

function handleSearch() {
  query.page = 1;
  loadUsers();
}

function handleReset() {
  query.keyword = '';
  query.status = undefined;
  query.page = 1;
  loadUsers();
}

function handleSizeChange() {
  query.page = 1;
  loadUsers();
}

function roleName(id: number) {
  return roleOptions.value.find((item) => item.id === id)?.name ?? String(id);
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  editUsername.value = '';
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

async function openEdit(row: UserApi.UserItem) {
  try {
    const detail = await getUserApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    editUsername.value = detail.username;
    Object.assign(form, {
      avatar: detail.avatar,
      email: detail.email,
      nickname: detail.nickname,
      password: '',
      phone: detail.phone,
      remark: detail.remark,
      roleIds: [...detail.roleIds],
      status: detail.status,
      username: detail.username,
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
    if (isEdit.value) {
      await updateUserApi(editId.value, {
        avatar: form.avatar.trim(),
        email: form.email.trim(),
        nickname: form.nickname.trim(),
        phone: form.phone.trim(),
        remark: form.remark.trim(),
        roleIds: form.roleIds,
        status: form.status,
      });
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createUserApi({
        avatar: form.avatar.trim(),
        email: form.email.trim(),
        nickname: form.nickname.trim(),
        password: form.password,
        phone: form.phone.trim(),
        remark: form.remark.trim(),
        roleIds: form.roleIds,
        status: form.status,
        username: form.username.trim(),
      });
      ElMessage.success($t('page.common.createSuccess'));
    }
    dialogVisible.value = false;
    await loadUsers();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleStatusChange(
  row: UserApi.UserItem,
  value: boolean | number | string,
) {
  const nextStatus = value ? 1 : 0;
  try {
    await updateUserStatusApi(row.id, nextStatus);
    row.status = nextStatus;
    ElMessage.success(
      nextStatus === 1
        ? $t('page.system.user.statusEnabled')
        : $t('page.system.user.statusDisabled'),
    );
  } catch {
    // 请求层已提示，开关保持原状态
  }
}

function openReset(row: UserApi.UserItem) {
  resetTarget.value = row;
  resetForm.password = '';
  resetVisible.value = true;
}

async function submitReset() {
  if (!resetFormRef.value || !resetTarget.value) return;
  const valid = await resetFormRef.value.validate().catch(() => false);
  if (!valid) return;
  resetSubmitting.value = true;
  try {
    await resetUserPasswordApi(resetTarget.value.id, resetForm.password);
    ElMessage.success($t('page.system.user.resetSuccess'));
    resetVisible.value = false;
  } catch {
    // 请求层已提示
  } finally {
    resetSubmitting.value = false;
  }
}

async function handleDelete(row: UserApi.UserItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.user.deleteConfirm', { name: row.username }),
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
    await deleteUserApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    if (users.value.length === 1 && query.page > 1) query.page -= 1;
    await loadUsers();
  } catch {
    // 请求层已提示
  }
}

onMounted(async () => {
  await Promise.all([loadRoles(), loadUsers()]);
});
</script>

<template>
  <div class="user-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          :placeholder="$t('page.system.user.searchPlaceholder')"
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
        <ElButton v-access:code="'system:user:create'" type="primary" @click="openCreate">
          {{ $t('page.system.user.newUser') }}
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="users" border stripe>
        <ElTableColumn :label="$t('page.system.user.username')" min-width="120" prop="username" />
        <ElTableColumn :label="$t('page.system.user.nickname')" min-width="120" prop="nickname" />
        <ElTableColumn :label="$t('page.system.user.role')" min-width="160">
          <template #default="{ row }">
            <ElTag
              v-for="roleId in row.roleIds"
              :key="roleId"
              class="role-tag"
              type="info"
            >
              {{ roleName(roleId) }}
            </ElTag>
            <span v-if="row.roleIds.length === 0">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.system.user.email')" min-width="180" prop="email" />
        <ElTableColumn :label="$t('page.system.user.phone')" min-width="130" prop="phone" />
        <ElTableColumn :label="$t('page.common.status')" min-width="140">
          <template #default="{ row }">
            <div class="status-cell">
              <ElTag :type="row.status === 1 ? 'success' : 'info'">
                {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
              </ElTag>
              <ElSwitch
                v-access:code="'system:user:update'"
                :disabled="row.username === 'admin'"
                :model-value="row.status === 1"
                @change="(value) => handleStatusChange(row, value)"
              />
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.common.createdAt')" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" :label="$t('page.common.actions')" width="260">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:user:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                {{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'system:user:reset-password'"
                link
                type="primary"
                @click="openReset(row)"
              >
                {{ $t('page.system.user.resetPassword') }}
              </ElButton>
              <ElButton
                v-access:code="'system:user:delete'"
                :disabled="row.username === 'admin'"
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

      <div class="pagination-row">
        <ElPagination
          v-model:current-page="query.page"
          v-model:page-size="query.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next"
          @current-change="loadUsers"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit
        ? $t('page.system.user.editUser')
        : $t('page.system.user.newUserTitle')"
      destroy-on-close
      width="560px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem v-if="!isEdit" :label="$t('page.system.user.username')" prop="username">
          <ElInput v-model="form.username" maxlength="32" :placeholder="$t('page.system.user.usernamePlaceholder')" />
        </ElFormItem>
        <ElFormItem v-if="!isEdit" :label="$t('page.system.user.password')" prop="password">
          <ElInput
            v-model="form.password"
            maxlength="64"
            :placeholder="$t('page.system.user.passwordPlaceholder')"
            show-password
            type="password"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.user.nickname')" prop="nickname">
          <ElInput v-model="form.nickname" :placeholder="$t('page.system.user.nicknamePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.user.avatar')" prop="avatar">
          <ElInput v-model="form.avatar" :placeholder="$t('page.system.user.avatarPlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.user.email')" prop="email">
          <ElInput v-model="form.email" :placeholder="$t('page.system.user.emailPlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.user.phone')" prop="phone">
          <ElInput v-model="form.phone" :placeholder="$t('page.system.user.phonePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.user.role')" prop="roleIds">
          <ElSelect
            v-model="form.roleIds"
            collapse-tags
            multiple
            :placeholder="$t('page.system.user.rolePlaceholder')"
            style="width: 100%"
          >
            <ElOption
              v-for="role in roleOptions"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('page.common.status')" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :disabled="isEdit && editUsername === 'admin'"
            :inactive-value="0"
            :active-text="$t('page.common.enabled')"
            :inactive-text="$t('page.common.disabled')"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.remark')" prop="remark">
          <ElInput
            v-model="form.remark"
            :rows="2"
            maxlength="200"
            :placeholder="$t('page.common.remarkOptional')"
            type="textarea"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="submitting" type="primary" @click="submitForm">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="resetVisible" destroy-on-close :title="$t('page.system.user.resetTitle')" width="420px">
      <ElForm
        ref="resetFormRef"
        :model="resetForm"
        :rules="resetRules"
        label-width="80px"
      >
        <ElFormItem :label="$t('page.system.user.newPassword')" prop="password">
          <ElInput
            v-model="resetForm.password"
            maxlength="64"
            :placeholder="$t('page.system.user.newPasswordPlaceholder')"
            show-password
            type="password"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="resetVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="resetSubmitting" type="primary" @click="submitReset">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.user-page {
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
  width: 220px;
}

.search-spacer {
  flex: 1;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.role-tag {
  margin-right: 4px;
}

.status-cell {
  display: flex;
  gap: 8px;
  align-items: center;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
