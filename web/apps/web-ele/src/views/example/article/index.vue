<!-- 约定
职责：示例文章管理页面（Vben 风格）：VxeGrid 搜索/分页表格 + 工具栏 + 抽屉表单。
该改哪里：修改文章列表行为或操作回调时编辑本文件；列定义与表单 Schema 在 data.ts，抽屉在 modules/。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；更新文章必须提交 0/1 状态；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { ArticleApi } from '#/api/example/article';
import type { DictApi } from '#/api/system/dict';

import { ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { $t } from '@vben/locales';

import { ElButton, ElMessage, ElMessageBox } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  deleteArticleApi,
  getArticleApi,
  getArticleListApi,
} from '#/api/example/article';
import { getDictByTypeApi } from '#/api/system/dict';

import { useColumns, useGridFormSchema } from './data';
import Form from './modules/form.vue';

defineOptions({ name: 'ExampleArticle' });

const categories = ref<DictApi.DictDataItem[]>([]);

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
          const result = await getArticleListApi({
            category: formValues.category || undefined,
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

async function loadCategories() {
  try {
    categories.value = await getDictByTypeApi('article_category');
  } catch {
    categories.value = [];
  }
}

void loadCategories();

function categoryLabel(value: string) {
  if (!value) return '-';
  return categories.value.find((item) => item.value === value)?.label ?? value;
}

function onRefresh() {
  gridApi.query();
}

function onActionClick({ code, row }: OnActionClickParams<ArticleApi.ArticleItem>) {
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

async function onEdit(row: ArticleApi.ArticleItem) {
  try {
    const detail = await getArticleApi(row.id);
    formDrawerApi.setData({ article: detail, isEdit: true }).open();
  } catch {
    // 请求层已提示
  }
}

function onCreate() {
  formDrawerApi.setData({ isEdit: false }).open();
}

async function onDelete(row: ArticleApi.ArticleItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.example.article.deleteConfirm', { title: row.title }),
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
    await deleteArticleApi(row.id);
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
    <div v-access:code="'example:article:list'" class="h-full">
      <Grid>
        <template #toolbar-tools>
          <ElButton
            v-access:code="'example:article:create'"
            type="primary"
            @click="onCreate"
          >
            <Plus class="size-5" />
            {{ $t('page.example.article.newArticle') }}
          </ElButton>
        </template>
        <template #category="{ row }">
          {{ categoryLabel(row.category) }}
        </template>
      </Grid>
    </div>
  </Page>
</template>
