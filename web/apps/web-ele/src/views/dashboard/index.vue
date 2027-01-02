<!-- 约定
职责：Clavis 首页，展示欢迎信息与系统统计卡片。
该改哪里：修改统计项/样式时编辑本文件；统计数据来自 src/api/system/stats.ts 的 getStatsApi。
禁止事项：不要引入其他开源管理框架命名；不要写死统计数字；业务路由由后端菜单下发。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { StatsApi } from '#/api/system/stats';

import { computed, onMounted, ref } from 'vue';

import { useUserStore } from '@vben/stores';

import { ElCard } from 'element-plus';

import { getStatsApi } from '#/api/system/stats';
import { $t } from '#/locales';

defineOptions({ name: 'Dashboard' });

const userStore = useUserStore();
const loading = ref(false);
const stats = ref<null | StatsApi.Stats>(null);

const displayName = computed(
  () =>
    userStore.userInfo?.realName ||
    userStore.userInfo?.username ||
    $t('page.dashboard.defaultName'),
);
const avatar = computed(
  () => userStore.userInfo?.avatar || '/clavis-avatar.svg',
);

const cards = computed(() => [
  {
    color: '#2563eb',
    key: 'userCount',
    label: $t('page.dashboard.userCount'),
    value: stats.value?.userCount ?? 0,
  },
  {
    color: '#7c3aed',
    key: 'roleCount',
    label: $t('page.dashboard.roleCount'),
    value: stats.value?.roleCount ?? 0,
  },
  {
    color: '#0891b2',
    key: 'menuCount',
    label: $t('page.dashboard.menuCount'),
    value: stats.value?.menuCount ?? 0,
  },
  {
    color: '#ea580c',
    key: 'apiCount',
    label: $t('page.dashboard.apiCount'),
    value: stats.value?.apiCount ?? 0,
  },
  {
    color: '#16a34a',
    key: 'articleCount',
    label: $t('page.dashboard.articleCount'),
    value: stats.value?.articleCount ?? 0,
  },
]);

onMounted(async () => {
  loading.value = true;
  try {
    stats.value = await getStatsApi();
  } catch {
    stats.value = null;
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="dashboard-page">
    <ElCard shadow="never" class="welcome-card">
      <div class="welcome-inner">
        <img :src="avatar" :alt="$t('page.dashboard.avatarAlt')" class="welcome-avatar" />
        <div>
          <h2 class="welcome-title">{{ $t('page.dashboard.welcome', { name: displayName }) }}</h2>
          <p class="welcome-subtitle">{{ $t('page.dashboard.subtitle') }}</p>
        </div>
      </div>
    </ElCard>

    <div v-loading="loading" class="stats-grid">
      <ElCard
        v-for="item in cards"
        :key="item.key"
        shadow="hover"
        class="stat-card"
      >
        <div class="stat-label">{{ item.label }}</div>
        <div class="stat-value" :style="{ color: item.color }">
          {{ item.value }}
        </div>
        <div class="stat-bar" :style="{ backgroundColor: item.color }"></div>
      </ElCard>
    </div>
  </div>
</template>

<style scoped>
.dashboard-page {
  padding: 16px;
}

.welcome-card {
  margin-bottom: 16px;
}

.welcome-inner {
  display: flex;
  gap: 16px;
  align-items: center;
}

.welcome-avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  object-fit: cover;
  background: #e0ecff;
}

.welcome-title {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.welcome-subtitle {
  margin: 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 16px;
}

.stat-card {
  position: relative;
  overflow: hidden;
}

.stat-label {
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.stat-value {
  margin-top: 8px;
  font-size: 30px;
  font-weight: 700;
  line-height: 1.2;
}

.stat-bar {
  position: absolute;
  bottom: 0;
  left: 0;
  width: 100%;
  height: 3px;
  opacity: 0.75;
}
</style>
