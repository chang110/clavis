<!-- 约定
职责：无权限 403 占位页面。
该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
禁止事项：避免引入其他开源管理框架命名；上游文件保持最小改动。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import { Fallback } from '@vben/common-ui';

defineOptions({ name: 'Fallback403Demo' });
</script>

<template>
  <Fallback status="403" />
</template>
