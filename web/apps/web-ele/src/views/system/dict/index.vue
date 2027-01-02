<!-- 约定
职责：系统字典管理页面，左侧管理字典类型，右侧按选中类型管理字典数据。
该改哪里：修改页面交互、联动或表单字段时编辑本文件；接口在 src/api/system/dict.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；删除类型会级联删除其数据需明确提示；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { DictApi } from '#/api/system/dict';

import { computed, onMounted, reactive, ref } from 'vue';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import {
  createDictDataApi,
  createDictTypeApi,
  deleteDictDataApi,
  deleteDictTypeApi,
  getDictDataListApi,
  getDictTypeListApi,
  updateDictDataApi,
  updateDictTypeApi,
} from '#/api/system/dict';
import { $t } from '#/locales';

interface TypeForm {
  code: string;
  name: string;
  remark: string;
  status: number;
}

interface DataForm {
  label: string;
  remark: string;
  sort: number;
  status: number;
  typeCode: string;
  value: string;
}

defineOptions({ name: 'SystemDict' });

// 左侧：字典类型
const typeLoading = ref(false);
const types = ref<DictApi.DictTypeItem[]>([]);
const typeTotal = ref(0);
const selectedType = ref<DictApi.DictTypeItem | null>(null);
const typeQuery = reactive<{
  keyword: string;
  page: number;
  pageSize: number;
  status: number | undefined;
}>({
  keyword: '',
  page: 1,
  pageSize: 10,
  status: undefined,
});

function emptyTypeForm(): TypeForm {
  return { code: '', name: '', remark: '', status: 1 };
}

const typeDialogVisible = ref(false);
const isTypeEdit = ref(false);
const typeEditId = ref(0);
const typeSubmitting = ref(false);
const typeFormRef = ref<FormInstance>();
const typeForm = reactive<TypeForm>(emptyTypeForm());

const typeRules = computed<FormRules>(() => ({
  code: [
    { message: $t('page.system.dict.typeCodeRequired'), required: true, trigger: 'blur' },
    { max: 50, message: $t('page.system.dict.typeCodeLength'), trigger: 'blur' },
  ],
  name: [
    { message: $t('page.system.dict.typeNameRequired'), required: true, trigger: 'blur' },
    { max: 50, message: $t('page.system.dict.typeNameLength'), trigger: 'blur' },
  ],
}));

// 右侧：字典数据
const dataLoading = ref(false);
const dataList = ref<DictApi.DictDataItem[]>([]);
const dataTotal = ref(0);
const dataQuery = reactive<{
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

function emptyDataForm(): DataForm {
  return { label: '', remark: '', sort: 0, status: 1, typeCode: '', value: '' };
}

const dataDialogVisible = ref(false);
const isDataEdit = ref(false);
const dataEditId = ref(0);
const dataSubmitting = ref(false);
const dataFormRef = ref<FormInstance>();
const dataForm = reactive<DataForm>(emptyDataForm());

const dataRules = computed<FormRules>(() => ({
  label: [
    { message: $t('page.system.dict.labelRequired'), required: true, trigger: 'blur' },
    { max: 100, message: $t('page.system.dict.labelLength'), trigger: 'blur' },
  ],
  value: [
    { message: $t('page.system.dict.valueRequired'), required: true, trigger: 'blur' },
    { max: 100, message: $t('page.system.dict.valueLength'), trigger: 'blur' },
  ],
}));

function normalizeTypeQuery() {
  return {
    keyword: typeQuery.keyword.trim() || undefined,
    page: typeQuery.page,
    pageSize: typeQuery.pageSize,
    status: typeof typeQuery.status === 'number' ? typeQuery.status : undefined,
  };
}

function normalizeDataQuery() {
  return {
    keyword: dataQuery.keyword.trim() || undefined,
    page: dataQuery.page,
    pageSize: dataQuery.pageSize,
    status: typeof dataQuery.status === 'number' ? dataQuery.status : undefined,
    typeCode: selectedType.value?.code,
  };
}

async function loadData() {
  if (!selectedType.value) {
    dataList.value = [];
    dataTotal.value = 0;
    return;
  }
  dataLoading.value = true;
  try {
    const result = await getDictDataListApi(normalizeDataQuery());
    dataList.value = result.list;
    dataTotal.value = result.total;
  } catch {
    dataList.value = [];
    dataTotal.value = 0;
  } finally {
    dataLoading.value = false;
  }
}

async function loadTypes(preferId?: number) {
  typeLoading.value = true;
  try {
    const result = await getDictTypeListApi(normalizeTypeQuery());
    types.value = result.list;
    typeTotal.value = result.total;
    const targetId = preferId ?? selectedType.value?.id ?? 0;
    const matched = result.list.find((item) => item.id === targetId) ?? result.list[0];
    if (matched) {
      selectedType.value = matched;
      dataQuery.page = 1;
      await loadData();
    } else {
      selectedType.value = null;
      dataList.value = [];
      dataTotal.value = 0;
    }
  } catch {
    types.value = [];
    typeTotal.value = 0;
    selectedType.value = null;
    dataList.value = [];
    dataTotal.value = 0;
  } finally {
    typeLoading.value = false;
  }
}

function handleTypeSearch() {
  typeQuery.page = 1;
  loadTypes();
}

function handleTypeReset() {
  typeQuery.keyword = '';
  typeQuery.status = undefined;
  typeQuery.page = 1;
  loadTypes();
}

function handleTypeSizeChange() {
  typeQuery.page = 1;
  loadTypes();
}

function typeRowClass({ row }: { row: DictApi.DictTypeItem }) {
  return row.id === selectedType.value?.id ? 'selected-row' : '';
}

async function handleSelectType(row: DictApi.DictTypeItem) {
  selectedType.value = row;
  dataQuery.keyword = '';
  dataQuery.status = undefined;
  dataQuery.page = 1;
  await loadData();
}

function handleDataSearch() {
  dataQuery.page = 1;
  loadData();
}

function handleDataReset() {
  dataQuery.keyword = '';
  dataQuery.status = undefined;
  dataQuery.page = 1;
  loadData();
}

function handleDataSizeChange() {
  dataQuery.page = 1;
  loadData();
}

function openTypeCreate() {
  isTypeEdit.value = false;
  typeEditId.value = 0;
  Object.assign(typeForm, emptyTypeForm());
  typeDialogVisible.value = true;
}

function openTypeEdit(row: DictApi.DictTypeItem) {
  isTypeEdit.value = true;
  typeEditId.value = row.id;
  Object.assign(typeForm, {
    code: row.code,
    name: row.name,
    remark: row.remark,
    status: row.status,
  });
  typeDialogVisible.value = true;
}

async function submitTypeForm() {
  if (!typeFormRef.value) return;
  const valid = await typeFormRef.value.validate().catch(() => false);
  if (!valid) return;
  typeSubmitting.value = true;
  try {
    const payload: DictApi.TypeSaveParams = {
      code: typeForm.code.trim(),
      name: typeForm.name.trim(),
      remark: typeForm.remark.trim(),
      status: typeForm.status,
    };
    let savedId = typeEditId.value;
    if (isTypeEdit.value) {
      const updated = await updateDictTypeApi(typeEditId.value, payload);
      savedId = updated.id;
      $t('page.common.updateSuccess');
    } else {
      const created = await createDictTypeApi(payload);
      savedId = created.id;
      $t('page.common.createSuccess');
    }
    typeDialogVisible.value = false;
    await loadTypes(savedId);
  } catch {
    // 请求层已提示
  } finally {
    typeSubmitting.value = false;
  }
}

async function handleTypeDelete(row: DictApi.DictTypeItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.dict.deleteTypeConfirm', { name: row.name }),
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
    await deleteDictTypeApi(row.id);
    $t('page.common.deleteSuccess');
    if (selectedType.value?.id === row.id) selectedType.value = null;
    if (types.value.length === 1 && typeQuery.page > 1) typeQuery.page -= 1;
    await loadTypes();
  } catch {
    // 请求层已提示
  }
}

function openDataCreate() {
  if (!selectedType.value) return;
  isDataEdit.value = false;
  dataEditId.value = 0;
  Object.assign(dataForm, emptyDataForm(), { typeCode: selectedType.value.code });
  dataDialogVisible.value = true;
}

function openDataEdit(row: DictApi.DictDataItem) {
  isDataEdit.value = true;
  dataEditId.value = row.id;
  Object.assign(dataForm, {
    label: row.label,
    remark: row.remark,
    sort: row.sort,
    status: row.status,
    typeCode: row.typeCode,
    value: row.value,
  });
  dataDialogVisible.value = true;
}

async function submitDataForm() {
  if (!dataFormRef.value || !selectedType.value) return;
  const valid = await dataFormRef.value.validate().catch(() => false);
  if (!valid) return;
  dataSubmitting.value = true;
  try {
    const payload: DictApi.DataSaveParams = {
      label: dataForm.label.trim(),
      remark: dataForm.remark.trim(),
      sort: dataForm.sort,
      status: dataForm.status,
      typeCode: selectedType.value.code,
      value: dataForm.value.trim(),
    };
    if (isDataEdit.value) {
      await updateDictDataApi(dataEditId.value, payload);
      $t('page.common.updateSuccess');
    } else {
      await createDictDataApi(payload);
      $t('page.common.createSuccess');
    }
    dataDialogVisible.value = false;
    await loadData();
  } catch {
    // 请求层已提示
  } finally {
    dataSubmitting.value = false;
  }
}

async function handleDataDelete(row: DictApi.DictDataItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.dict.deleteDataConfirm', { label: row.label }),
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
    await deleteDictDataApi(row.id);
    $t('page.common.deleteSuccess');
    if (dataList.value.length === 1 && dataQuery.page > 1) dataQuery.page -= 1;
    await loadData();
  } catch {
    // 请求层已提示
  }
}

onMounted(() => {
  loadTypes();
});
</script>

<template>
  <div class="dict-page">
    <ElCard class="type-panel" shadow="never">
      <template #header>
        <div class="panel-header">
          <span class="panel-title">{{ $t('page.system.dict.typeListTitle') }}</span>
          <ElButton
            v-access:code="'system:dict:create'"
            size="small"
            type="primary"
            @click="openTypeCreate"
          >
            {{ $t('page.system.dict.newType') }}
          </ElButton>
        </div>
      </template>

      <div class="filter-row">
        <ElInput
          v-model="typeQuery.keyword"
          clearable
          :placeholder="$t('page.system.dict.typeSearchPlaceholder')"
          @keyup.enter="handleTypeSearch"
        />
        <ElSelect v-model="typeQuery.status" clearable :placeholder="$t('page.common.status')">
          <ElOption :label="$t('page.common.enabled')" :value="1" />
          <ElOption :label="$t('page.common.disabled')" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleTypeSearch">{{ $t('page.common.query') }}</ElButton>
        <ElButton @click="handleTypeReset">{{ $t('page.common.reset') }}</ElButton>
      </div>

      <ElTable
        v-loading="typeLoading"
        :data="types"
        :row-class-name="typeRowClass"
        border
        highlight-current-row
        row-key="id"
        @row-click="handleSelectType"
      >
        <ElTableColumn :label="$t('page.system.dict.typeCode')" min-width="130" prop="code" />
        <ElTableColumn :label="$t('page.system.dict.typeName')" min-width="110" prop="name" />
        <ElTableColumn :label="$t('page.common.status')" min-width="70">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.common.actions')" width="110">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:dict:update'"
                link
                type="primary"
                @click.stop="openTypeEdit(row)"
              >
{{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'system:dict:delete'"
                link
                type="danger"
                @click.stop="handleTypeDelete(row)"
              >
{{ $t('page.common.delete') }}
              </ElButton>
            </div>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination-row">
        <ElPagination
          v-model:current-page="typeQuery.page"
          v-model:page-size="typeQuery.pageSize"
          :page-sizes="[10, 20, 50]"
          :total="typeTotal"
          layout="total, sizes, prev, pager, next"
          small
          @current-change="() => loadTypes()"
          @size-change="handleTypeSizeChange"
        />
      </div>
    </ElCard>

    <ElCard class="data-panel" shadow="never">
      <template #header>
        <div class="panel-header">
          <div class="panel-title-wrap">
            <span class="panel-title">{{ $t('page.system.dict.dataListTitle') }}</span>
            <ElTag v-if="selectedType" type="primary">{{ selectedType.code }}</ElTag>
            <span v-else class="panel-hint">{{ $t('page.system.dict.selectTypeHint') }}</span>
          </div>
          <ElButton
            v-access:code="'system:dict:create'"
            :disabled="!selectedType"
            size="small"
            type="primary"
            @click="openDataCreate"
          >
            {{ $t('page.system.dict.newData') }}
          </ElButton>
        </div>
      </template>

      <div class="filter-row">
        <ElInput
          v-model="dataQuery.keyword"
          :disabled="!selectedType"
          clearable
          :placeholder="$t('page.system.dict.dataSearchPlaceholder')"
          @keyup.enter="handleDataSearch"
        />
        <ElSelect
          v-model="dataQuery.status"
          :disabled="!selectedType"
          clearable
          :placeholder="$t('page.common.status')"
        >
          <ElOption :label="$t('page.common.enabled')" :value="1" />
          <ElOption :label="$t('page.common.disabled')" :value="0" />
        </ElSelect>
        <ElButton :disabled="!selectedType" type="primary" @click="handleDataSearch">
          {{ $t('page.common.query') }}
        </ElButton>
        <ElButton :disabled="!selectedType" @click="handleDataReset">{{ $t('page.common.reset') }}</ElButton>
      </div>

      <ElTable v-loading="dataLoading" :data="dataList" border stripe>
        <ElTableColumn :label="$t('page.system.dict.dataLabel')" min-width="130" prop="label" />
        <ElTableColumn :label="$t('page.system.dict.dataValue')" min-width="120" prop="value" />
        <ElTableColumn :label="$t('page.common.sort')" min-width="70" prop="sort" />
        <ElTableColumn :label="$t('page.common.status')" min-width="80">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.common.remark')" min-width="140" prop="remark" show-overflow-tooltip />
        <ElTableColumn :label="$t('page.common.actions')" width="120">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:dict:update'"
                link
                type="primary"
                @click="openDataEdit(row)"
              >
{{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'system:dict:delete'"
                link
                type="danger"
                @click="handleDataDelete(row)"
              >
{{ $t('page.common.delete') }}
              </ElButton>
            </div>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination-row">
        <ElPagination
          v-model:current-page="dataQuery.page"
          v-model:page-size="dataQuery.pageSize"
          :disabled="!selectedType"
          :page-sizes="[10, 20, 50, 100]"
          :total="dataTotal"
          layout="total, sizes, prev, pager, next"
          @current-change="loadData"
          @size-change="handleDataSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="typeDialogVisible"
      :title="isTypeEdit ? $t('page.system.dict.editType') : $t('page.system.dict.newTypeTitle')"
      destroy-on-close
      width="500px"
      @closed="typeFormRef?.clearValidate()"
    >
      <ElForm ref="typeFormRef" :model="typeForm" :rules="typeRules" label-width="88px">
        <ElFormItem :label="$t('page.system.dict.typeCode')" prop="code">
          <ElInput v-model="typeForm.code" maxlength="50" :placeholder="$t('page.system.dict.typeCodePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.dict.typeName')" prop="name">
          <ElInput v-model="typeForm.name" maxlength="50" :placeholder="$t('page.system.dict.typeNamePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.status')" prop="status">
          <ElSwitch
            v-model="typeForm.status"
            :active-value="1"
            :inactive-value="0"
            :active-text="$t('page.common.enabled')"
            :inactive-text="$t('page.common.disabled')"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.remark')" prop="remark">
          <ElInput
            v-model="typeForm.remark"
            :rows="2"
            maxlength="200"
            :placeholder="$t('page.common.remarkOptional')"
            type="textarea"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="typeDialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="typeSubmitting" type="primary" @click="submitTypeForm">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="dataDialogVisible"
      :title="isDataEdit ? $t('page.system.dict.editData') : $t('page.system.dict.newDataTitle')"
      destroy-on-close
      width="520px"
      @closed="dataFormRef?.clearValidate()"
    >
      <ElForm ref="dataFormRef" :model="dataForm" :rules="dataRules" label-width="88px">
        <ElFormItem :label="$t('page.system.dict.typeCode')">
          <ElInput :model-value="selectedType?.code ?? dataForm.typeCode" disabled />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.dict.dataLabel')" prop="label">
          <ElInput v-model="dataForm.label" maxlength="100" :placeholder="$t('page.system.dict.dataLabelPlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.dict.dataValue')" prop="value">
          <ElInput v-model="dataForm.value" maxlength="100" :placeholder="$t('page.system.dict.dataValuePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.sort')" prop="sort">
          <ElInputNumber v-model="dataForm.sort" :min="0" :step="1" controls-position="right" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.status')" prop="status">
          <ElSwitch
            v-model="dataForm.status"
            :active-value="1"
            :inactive-value="0"
            :active-text="$t('page.common.enabled')"
            :inactive-text="$t('page.common.disabled')"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.remark')" prop="remark">
          <ElInput
            v-model="dataForm.remark"
            :rows="2"
            maxlength="200"
            :placeholder="$t('page.common.remarkOptional')"
            type="textarea"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dataDialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="dataSubmitting" type="primary" @click="submitDataForm">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.dict-page {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  padding: 16px;
}

.type-panel {
  flex: 0 0 430px;
  min-width: 0;
}

.data-panel {
  flex: 1;
  min-width: 0;
}

.panel-header {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
}

.panel-title-wrap {
  display: flex;
  gap: 8px;
  align-items: center;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
}

.panel-hint {
  color: #909399;
  font-size: 12px;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-bottom: 12px;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.type-panel :deep(.selected-row) {
  --el-table-tr-bg-color: #ecf5ff;
}

@media (width <= 1100px) {
  .dict-page {
    flex-wrap: wrap;
  }

  .type-panel {
    flex: 1 1 100%;
  }
}
</style>
