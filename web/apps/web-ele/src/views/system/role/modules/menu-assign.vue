<!-- 约定
职责：角色分配菜单抽屉（ElTree 勾选，回显仅勾选叶子节点并合并半选父节点保存）。
该改哪里：调整菜单分配交互时编辑本文件；接口在 src/api/system/role.ts 与 src/api/system/menu.ts。
禁止事项：不要在前端绕过后端校验；不要回显父节点为直接勾选（避免级联授予写权限）；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { RoleApi } from '#/api/system/role';

import type { MenuApi } from '#/api/system/menu';

import { nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { ElMessage, ElTree } from 'element-plus';

import { MENU_TITLE_KEYS } from '#/api/core/menu';
import { getMenuListApi } from '#/api/system/menu';
import { getRoleMenusApi, updateRoleMenusApi } from '#/api/system/role';

defineOptions({ name: 'SystemRoleMenuAssign' });

const target = ref<RoleApi.RoleItem>();
const treeRef = ref<InstanceType<typeof ElTree>>();
const menuOptions = ref<MenuApi.MenuItem[]>([]);
const loading = ref(false);

function localizeMenuTree(items: MenuApi.MenuItem[]): MenuApi.MenuItem[] {
  return items.map((item) => {
    const titleKey = MENU_TITLE_KEYS[item.name];
    return {
      ...item,
      children: item.children ? localizeMenuTree(item.children) : item.children,
      name: titleKey ? $t(titleKey) : item.name,
    };
  });
}

function collectLeafMenuIds(items: MenuApi.MenuItem[]): number[] {
  const leafIds: number[] = [];
  for (const item of items) {
    if (item.children && item.children.length > 0) {
      leafIds.push(...collectLeafMenuIds(item.children));
    } else {
      leafIds.push(Number(item.id));
    }
  }
  return leafIds;
}

const [Drawer, drawerApi] = useVbenDrawer({
  onConfirm: submit,
  async onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<RoleApi.RoleItem>();
    if (!data) return;
    target.value = data;
    menuOptions.value = [];
    loading.value = true;
    try {
      const [tree, binding] = await Promise.all([
        getMenuListApi({}),
        getRoleMenusApi(data.id),
      ]);
      menuOptions.value = localizeMenuTree(tree);
      await nextTick();
      // 只回显叶子节点：父节点若被直接勾选会级联勾选全部后代，导致只读角色被授予写按钮权限。
      const boundIds = new Set((binding.menuIds ?? []).map((id) => Number(id)));
      const checkedLeafIds = collectLeafMenuIds(menuOptions.value).filter(
        (id) => boundIds.has(id),
      );
      treeRef.value?.setCheckedKeys(checkedLeafIds);
    } catch {
      drawerApi.close();
    } finally {
      loading.value = false;
    }
  },
});

async function submit() {
  if (!target.value || !treeRef.value) return;
  const checked = treeRef.value.getCheckedKeys(false);
  const halfChecked = treeRef.value.getHalfCheckedKeys();
  const menuIds = [
    ...new Set([...checked, ...halfChecked].map((id) => Number(id))),
  ].sort((a, b) => a - b);
  drawerApi.lock();
  try {
    await updateRoleMenusApi(target.value.id, menuIds);
    ElMessage.success($t('page.system.role.menuAssignSuccess'));
    drawerApi.close();
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}
</script>

<template>
  <Drawer
    class="w-full max-w-150"
    :title="$t('page.system.role.assignMenus')"
  >
    <div
      v-loading="loading"
      class="mx-4 max-h-[60vh] min-h-32 overflow-auto rounded-md border p-2"
    >
      <ElTree
        v-if="menuOptions.length > 0"
        ref="treeRef"
        default-expand-all
        :data="menuOptions"
        node-key="id"
        :props="{ children: 'children', label: 'name' }"
        show-checkbox
      />
      <div
        v-else-if="!loading"
        class="py-8 text-center text-sm text-muted-foreground"
      >
        {{ $t('page.system.role.noMenus') }}
      </div>
    </div>
  </Drawer>
</template>
