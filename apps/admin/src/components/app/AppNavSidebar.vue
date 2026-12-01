<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { storeToRefs } from "pinia";
import { NButton, NIcon, NInput, NScrollbar, NSpin } from "naive-ui";
import {
  AddOutline,
  ChevronDownOutline,
  ChevronForwardOutline,
  FolderOpenOutline,
  FolderOutline,
  SearchOutline
} from "@vicons/ionicons5";
import { useAppsStore } from "@/stores/apps";
import { useAppForm } from "@/composables/useAppForm";
import { useAuthStore } from "@/stores/auth";
import { useUiStore } from "@/stores/ui";
import { stripScheme } from "@/lib/format";
import type { AppMain } from "@/api/types";

const emit = defineEmits<{ navigate: [] }>();

const route = useRoute();
const appsStore = useAppsStore();
const authStore = useAuthStore();
const uiStore = useUiStore();
const { apps, loading } = storeToRefs(appsStore);
const appForm = useAppForm();

const COLLAPSED_STORAGE_KEY = "ruto_admin_app_groups_collapsed";
const UNGROUPED = "";

interface AppGroup {
  name: string;
  apps: AppMain[];
}

const search = ref("");
const scope = ref<"mine" | "all">("mine");
const collapsed = ref<Set<string>>(readCollapsed());

function readCollapsed(): Set<string> {
  try {
    const raw = JSON.parse(localStorage.getItem(COLLAPSED_STORAGE_KEY) || "[]");
    return new Set(Array.isArray(raw) ? raw.filter((v) => typeof v === "string") : []);
  } catch {
    return new Set();
  }
}

function storeCollapsed(): void {
  localStorage.setItem(COLLAPSED_STORAGE_KEY, JSON.stringify(Array.from(collapsed.value)));
}

const currentId = computed(() => (typeof route.params.id === "string" ? route.params.id : null));

const showScopeFilter = computed(() => !authStore.hasFullAppAccess);

const filtered = computed<AppMain[]>(() => {
  let list = apps.value;
  if (showScopeFilter.value && scope.value === "mine") {
    list = list.filter((app) => authStore.canManageApp(app.id));
  }
  const query = search.value.trim().toLowerCase();
  if (!query) {
    return list;
  }
  return list.filter((app) =>
    [app.name, app.id, app.path_prefix, app.group, app.backend?.url]
      .join(" ")
      .toLowerCase()
      .includes(query)
  );
});

const groups = computed<AppGroup[]>(() => {
  const byName = new Map<string, AppMain[]>();
  for (const app of filtered.value) {
    const name = app.group.trim();
    const bucket = byName.get(name);
    if (bucket) {
      bucket.push(app);
    } else {
      byName.set(name, [app]);
    }
  }
  const named = Array.from(byName.entries())
    .filter(([name]) => name !== UNGROUPED)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([name, items]) => ({ name, apps: items }));
  const ungrouped = byName.get(UNGROUPED);
  if (ungrouped) {
    named.push({ name: UNGROUPED, apps: ungrouped });
  }
  return named;
});

const hasGroups = computed(() => apps.value.some((app) => app.group.trim() !== UNGROUPED));

function isCollapsed(group: AppGroup): boolean {
  return !search.value.trim() && collapsed.value.has(group.name);
}

function toggleGroup(group: AppGroup): void {
  const next = new Set(collapsed.value);
  if (next.has(group.name)) {
    next.delete(group.name);
  } else {
    next.add(group.name);
  }
  collapsed.value = next;
  storeCollapsed();
}

function expandGroupOf(appId: string | null): void {
  if (!appId) return;
  const app = appsStore.getById(appId);
  if (!app) return;
  const name = app.group.trim();
  if (!collapsed.value.has(name)) return;
  const next = new Set(collapsed.value);
  next.delete(name);
  collapsed.value = next;
  storeCollapsed();
}

watch(
  [currentId, apps],
  ([id]) => {
    expandGroupOf(id);
    if (id) uiStore.setLastAppId(id);
  },
  { immediate: true }
);

function hasGrpc(app: AppMain): boolean {
  return Boolean((app.backend?.grpc_url || "").trim());
}

onMounted(() => {
  void appsStore.ensureLoaded();
});
</script>

<template>
  <div class="app-nav">
    <div class="app-nav__head">
      <div class="app-nav__heading">
        <span class="section-label">Applications</span>
        <span class="app-nav__count mono">{{ filtered.length }}</span>
      </div>
      <NButton
        v-if="authStore.isAdmin"
        size="tiny"
        type="primary"
        secondary
        @click="appForm.open(null)"
      >
        <template #icon><NIcon :component="AddOutline" /></template>
        New
      </NButton>
    </div>

    <div class="app-nav__search">
      <NInput v-model:value="search" size="small" placeholder="Filter applications…" clearable>
        <template #prefix><NIcon :component="SearchOutline" /></template>
      </NInput>
    </div>

    <div v-if="showScopeFilter" class="app-nav__scope">
      <button
        type="button"
        class="scope-btn"
        :class="{ 'scope-btn--active': scope === 'mine' }"
        @click="scope = 'mine'"
      >
        My apps
      </button>
      <button
        type="button"
        class="scope-btn"
        :class="{ 'scope-btn--active': scope === 'all' }"
        @click="scope = 'all'"
      >
        All apps
      </button>
    </div>

    <NScrollbar class="app-nav__list">
      <NSpin :show="loading" size="small">
        <div v-if="!loading && filtered.length === 0" class="app-nav__empty muted">
          No applications
        </div>
        <div
          v-for="group in groups"
          :key="group.name || '__ungrouped'"
          class="app-group"
          :class="{
            'app-group--named': hasGroups && group.name,
            'app-group--collapsed': isCollapsed(group)
          }"
        >
          <button
            v-if="hasGroups && group.name"
            type="button"
            class="app-group__head"
            @click="toggleGroup(group)"
          >
            <NIcon
              class="app-group__chevron"
              :component="isCollapsed(group) ? ChevronForwardOutline : ChevronDownOutline"
            />
            <NIcon
              class="app-group__folder"
              :component="isCollapsed(group) ? FolderOutline : FolderOpenOutline"
            />
            <span class="app-group__name">{{ group.name }}</span>
            <span class="app-group__count mono">{{ group.apps.length }}</span>
          </button>
          <div v-else-if="hasGroups" class="app-group__divider">
            <span>Ungrouped</span>
          </div>
          <div v-if="!isCollapsed(group)" class="app-group__body">
            <RouterLink
              v-for="app in group.apps"
              :key="app.id"
              :to="{ name: 'app-workspace', params: { id: app.id } }"
              class="app-item"
              :class="{
                'app-item--active': app.id === currentId,
                'app-item--inactive': !app.active
              }"
              @click="emit('navigate')"
            >
              <span class="app-item__top">
                <span class="app-item__name">{{ app.name || app.id }}</span>
                <span class="app-item__badges">
                  <span v-if="!app.active" class="app-item__badge app-item__badge--off">off</span>
                  <span v-if="hasGrpc(app)" class="app-item__badge app-item__badge--grpc">gRPC</span>
                </span>
              </span>
              <span class="app-item__meta">
                <span class="app-item__prefix mono">{{ app.path_prefix || "/" }}</span>
                <span class="app-item__backend">{{ stripScheme(app.backend?.url) || "—" }}</span>
              </span>
            </RouterLink>
          </div>
        </div>
      </NSpin>
    </NScrollbar>
  </div>
</template>

<style scoped>
.app-nav {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

.app-nav__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 14px 10px;
}

.app-nav__heading {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.app-nav__count {
  font-size: 11px;
  padding: 0 6px;
  border-radius: 999px;
  background: var(--c-surface-2);
  color: var(--c-text-3);
  line-height: 1.65;
}

.app-nav__search {
  padding: 0 12px 10px;
}

.app-nav__scope {
  display: flex;
  gap: 4px;
  padding: 0 12px 10px;
}

.scope-btn {
  flex: 1 1 0;
  padding: 5px 8px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: transparent;
  color: var(--c-text-3);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease;
}

.scope-btn:hover {
  color: var(--c-text);
  background: var(--c-hover);
}

.scope-btn--active {
  color: var(--c-primary);
  background: var(--c-primary-soft);
  border-color: var(--c-primary-border);
}

.app-nav__list {
  flex: 1 1 auto;
  min-height: 0;
  padding-bottom: 12px;
}

.app-nav__empty {
  padding: 24px 16px;
  text-align: center;
  font-size: 13px;
}

.app-group--named {
  margin: 4px 8px 6px;
}

.app-group__head {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  padding: 6px 8px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--c-text-2);
  font-size: 11.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.12s ease, color 0.12s ease;
}

.app-group__head:hover {
  background: var(--c-hover);
  color: var(--c-text);
}

.app-group__folder {
  flex-shrink: 0;
  font-size: 14px;
  color: var(--c-text-3);
}

.app-group__chevron {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--c-text-3);
}

.app-group__name {
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-group__count {
  flex-shrink: 0;
  font-size: 10.5px;
  font-weight: 600;
  color: var(--c-text-3);
  background: var(--c-surface-2);
  border-radius: 999px;
  padding: 0 6px;
  line-height: 1.6;
}

.app-group--named .app-group__body {
  padding: 2px 0 0 8px;
  margin-left: 11px;
  border-left: 1px solid var(--c-border);
}

.app-group--named .app-item {
  margin: 2px 0;
}

.app-group__divider {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 12px 14px 4px;
  font-size: 10.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.07em;
  color: var(--c-text-3);
}

.app-group__divider::after {
  content: "";
  flex: 1 1 auto;
  height: 1px;
  background: var(--c-border);
}

.app-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 8px 10px;
  margin: 2px 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  transition: background-color 0.12s ease, border-color 0.12s ease;
}

.app-item:hover {
  background: var(--c-hover);
}

.app-item--active {
  background: var(--c-primary-soft);
  border-color: var(--c-primary-border);
}

.app-item--inactive {
  opacity: 0.68;
}

.app-item__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.app-item__name {
  font-size: 13px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-item--active .app-item__name {
  color: var(--c-primary);
}

.app-item__badges {
  display: inline-flex;
  gap: 4px;
  flex-shrink: 0;
}

.app-item__badge {
  font-size: 9.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  padding: 1px 5px;
  border-radius: 999px;
  line-height: 1.45;
}

.app-item__badge--off {
  background: var(--c-warning-soft);
  color: var(--c-warning);
}

.app-item__badge--grpc {
  background: var(--c-badge-grpc-bg);
  color: var(--c-badge-grpc-fg);
}

.app-item__meta {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 11px;
  color: var(--c-text-3);
  overflow: hidden;
}

.app-item__prefix {
  color: var(--c-text-2);
  flex-shrink: 0;
}

.app-item__backend {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
