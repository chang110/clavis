<!-- 约定
职责：示例文章管理页面，支持按标题/分类/状态筛选、分页、文章增删改。
该改哪里：修改页面交互或表单字段时编辑本文件；接口在 src/api/example/article.ts，分类选项来自字典 article_category。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；更新文章必须提交 0/1 状态；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { DictApi } from '#/api/system/dict';
import type { ArticleApi } from '#/api/example/article';

import { computed, onMounted, reactive, ref } from 'vue';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import { getDictByTypeApi } from '#/api/system/dict';
import {
  createArticleApi,
  deleteArticleApi,
  getArticleApi,
  getArticleListApi,
  updateArticleApi,
} from '#/api/example/article';
import { $t } from '#/locales';

interface ArticleForm {
  author: string;
  category: string;
  content: string;
  status: number;
  title: string;
}

defineOptions({ name: 'ExampleArticle' });

const loading = ref(false);
const articles = ref<ArticleApi.ArticleItem[]>([]);
const total = ref(0);
const categories = ref<DictApi.DictDataItem[]>([]);

const query = reactive<{
  category: string | undefined;
  keyword: string;
  page: number;
  pageSize: number;
  status: number | undefined;
}>({
  category: undefined,
  keyword: '',
  page: 1,
  pageSize: 20,
  status: undefined,
});

function emptyForm(): ArticleForm {
  return { author: '', category: '', content: '', status: 1, title: '' };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<ArticleForm>(emptyForm());

const rules = computed<FormRules>(() => ({
  title: [
    { message: $t('page.example.article.titleRequired'), required: true, trigger: 'blur' },
    { max: 200, message: $t('page.example.article.titleLength'), trigger: 'blur' },
  ],
}));

function normalizeQuery() {
  return {
    category: query.category || undefined,
    keyword: query.keyword.trim() || undefined,
    page: query.page,
    pageSize: query.pageSize,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadArticles() {
  loading.value = true;
  try {
    const result = await getArticleListApi(normalizeQuery());
    articles.value = result.list;
    total.value = result.total;
  } catch {
    articles.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadCategories() {
  try {
    categories.value = await getDictByTypeApi('article_category');
  } catch {
    categories.value = [];
  }
}

function handleSearch() {
  query.page = 1;
  loadArticles();
}

function handleReset() {
  query.keyword = '';
  query.category = undefined;
  query.status = undefined;
  query.page = 1;
  loadArticles();
}

function handleSizeChange() {
  query.page = 1;
  loadArticles();
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function categoryLabel(value: string) {
  if (!value) return '-';
  return categories.value.find((item) => item.value === value)?.label ?? value;
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

async function openEdit(row: ArticleApi.ArticleItem) {
  try {
    const detail = await getArticleApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    Object.assign(form, {
      author: detail.author,
      category: detail.category,
      content: detail.content,
      status: detail.status,
      title: detail.title,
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
    const payload: ArticleApi.SaveParams = {
      author: form.author.trim(),
      category: form.category,
      content: form.content,
      status: form.status,
      title: form.title.trim(),
    };
    if (isEdit.value) {
      await updateArticleApi(editId.value, payload);
      $t('page.common.updateSuccess');
    } else {
      await createArticleApi(payload);
      $t('page.common.createSuccess');
    }
    dialogVisible.value = false;
    await loadArticles();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(row: ArticleApi.ArticleItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.example.article.deleteConfirm', { title: row.title }),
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
    await deleteArticleApi(row.id);
    $t('page.common.deleteSuccess');
    if (articles.value.length === 1 && query.page > 1) query.page -= 1;
    await loadArticles();
  } catch {
    // 请求层已提示
  }
}

onMounted(async () => {
  await Promise.all([loadCategories(), loadArticles()]);
});
</script>

<template>
  <div class="article-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          :placeholder="$t('page.example.article.searchPlaceholder')"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.category"
          class="search-item narrow"
          clearable
          :placeholder="$t('page.example.article.allCategories')"
        >
          <ElOption
            v-for="item in categories"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
        <ElSelect v-model="query.status" class="search-item narrow" clearable :placeholder="$t('page.common.allStatus')">
          <ElOption :label="$t('page.common.enabled')" :value="1" />
          <ElOption :label="$t('page.common.disabled')" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleSearch">{{ $t('page.common.query') }}</ElButton>
        <ElButton @click="handleReset">{{ $t('page.common.reset') }}</ElButton>
        <div class="search-spacer"></div>
        <ElButton v-access:code="'example:article:create'" type="primary" @click="openCreate">
          {{ $t('page.example.article.newArticle') }}
        </ElButton>
      </div>
    </ElCard>

    <ElCard v-access:code="'example:article:list'" shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="articles" border stripe>
        <ElTableColumn :label="$t('page.example.article.title')" min-width="220" prop="title" show-overflow-tooltip />
        <ElTableColumn :label="$t('page.example.article.category')" min-width="110">
          <template #default="{ row }">{{ categoryLabel(row.category) }}</template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.example.article.author')" min-width="110" prop="author" />
        <ElTableColumn :label="$t('page.common.status')" min-width="80">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.common.createdAt')" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" :label="$t('page.common.actions')" width="140">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'example:article:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                {{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'example:article:delete'"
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
          @current-change="loadArticles"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit ? $t('page.example.article.editArticle') : $t('page.example.article.newArticleTitle')"
      destroy-on-close
      width="620px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem :label="$t('page.example.article.title')" prop="title">
          <ElInput v-model="form.title" maxlength="200" :placeholder="$t('page.example.article.titlePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.example.article.category')" prop="category">
          <ElSelect
            v-model="form.category"
            clearable
            :placeholder="$t('page.example.article.categoryPlaceholder')"
            style="width: 100%"
          >
            <ElOption
              v-for="item in categories"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('page.example.article.author')" prop="author">
          <ElInput v-model="form.author" maxlength="50" :placeholder="$t('page.example.article.authorPlaceholder')" />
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
        <ElFormItem :label="$t('page.example.article.content')" prop="content">
          <ElInput
            v-model="form.content"
            :rows="6"
            :placeholder="$t('page.example.article.contentPlaceholder')"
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
  </div>
</template>

<style scoped>
.article-page {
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

.search-item.narrow {
  width: 140px;
}

.search-spacer {
  flex: 1;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
