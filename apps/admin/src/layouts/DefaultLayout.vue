<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, watch } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import {
  NButton,
  NDropdown,
  NIcon,
  NScrollbar,
  NSwitch,
  NTooltip,
  type DropdownOption
} from "naive-ui";
import {
  AppsOutline,
  BanOutline,
  GitPullRequestOutline,
  GridOutline,
  KeyOutline,
  LinkOutline,
  LogOutOutline,
  MenuOutline,
  OptionsOutline,
  PeopleOutline,
  PersonOutline,
  PulseOutline,
  SearchOutline,
  ServerOutline,
  ShieldCheckmarkOutline
} from "@vicons/ionicons5";
import { storeToRefs } from "pinia";
import { useAuthStore } from "@/stores/auth";
import { useAppsStore } from "@/stores/apps";
import { useUiStore, SIDEBAR_MAX_WIDTH, SIDEBAR_MIN_WIDTH } from "@/stores/ui";
import { useSnapshotStore } from "@/stores/snapshot";
import { useChangeRequestsStore } from "@/stores/changeRequests";
import { useConfirm } from "@/composables/useConfirm";
import {
  ROOT_SECTIONS,
  useContextNav,
  type AccessSectionId,
  type RootSectionId,
  type SecuritySectionId
} from "@/composables/useContextNav";
import BrandLogo from "@/components/common/BrandLogo.vue";
import ThemeSwitcher from "@/components/common/ThemeSwitcher.vue";
import SnapshotStatusPopover from "@/components/common/SnapshotStatusPopover.vue";
import CommandPalette from "@/components/common/CommandPalette.vue";
import AppNavSidebar from "@/components/app/AppNavSidebar.vue";
import AppFormDrawer from "@/components/app/AppFormDrawer.vue";

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const appsStore = useAppsStore();
const uiStore = useUiStore();
const snapshotStore = useSnapshotStore();
const changeRequestsStore = useChangeRequestsStore();
const contextNav = useContextNav();
const { confirmAction } = useConfirm();
const { sidebarWidth, mobileSidebarOpen } = storeToRefs(uiStore);

const profileName = computed(
  () => authStore.profile?.name || authStore.profile?.username || "Unknown"
);
const profileInitial = computed(() => profileName.value.trim().charAt(0).toUpperCase() || "U");

type DomainId = "dashboard" | "apps" | "gateways" | "security" | "root" | "cr" | "access";

const activeDomain = computed<DomainId>(() => {
  switch (route.name) {
    case "apps":
    case "app-workspace":
      return "apps";
    case "gateways":
      return "gateways";
    case "security":
    case "blocked-clients":
      return "security";
    case "root-config":
      return "root";
    case "change-requests":
      return "cr";
    case "users":
      return "access";
    default:
      return "dashboard";
  }
});

interface RailItem {
  id: DomainId;
  label: string;
  icon: unknown;
  badge?: number;
  dot?: "success" | "warning" | "error";
  go: () => void;
}

const gatewayDot = computed<"success" | "warning" | "error" | undefined>(() => {
  if (snapshotStore.offlineCount > 0) return "error";
  if (snapshotStore.behindCount > 0) return "warning";
  if (snapshotStore.onlineCount > 0) return "success";
  return undefined;
});

function openAppsDomain(): void {
  const remembered = uiStore.lastAppId;
  if (remembered && appsStore.getById(remembered)) {
    void router.push({ name: "app-workspace", params: { id: remembered } });
    return;
  }
  const first = appsStore.apps[0];
  if (first) {
    void router.push({ name: "app-workspace", params: { id: first.id } });
    return;
  }
  void router.push({ name: "apps" });
}

const railItems = computed<RailItem[]>(() => {
  const items: RailItem[] = [
    {
      id: "dashboard",
      label: "Dashboard",
      icon: GridOutline,
      go: () => void router.push({ name: "dashboard" })
    },
    {
      id: "apps",
      label: "Applications",
      icon: AppsOutline,
      go: openAppsDomain
    },
    {
      id: "gateways",
      label: "Gateways",
      icon: ServerOutline,
      dot: gatewayDot.value,
      go: () => void router.push({ name: "gateways" })
    },
    {
      id: "security",
      label: "Security & Blocks",
      icon: ShieldCheckmarkOutline,
      dot: contextNav.securityStats.activeBlocks > 0 ? "error" : undefined,
      go: () => {
        contextNav.setSecuritySection("overview");
        void router.push({ name: "security" });
      }
    },
    {
      id: "root",
      label: "Root Configuration",
      icon: OptionsOutline,
      dot: contextNav.rootDirtySections.value.size > 0 ? "warning" : undefined,
      go: () => void router.push({ name: "root-config" })
    }
  ];

  if (authStore.isAdmin) {
    items.push(
      {
        id: "cr",
        label: "Change Requests",
        icon: GitPullRequestOutline,
        badge: changeRequestsStore.pendingCount,
        go: () => void router.push({ name: "change-requests" })
      },
      {
        id: "access",
        label: "Users & Access",
        icon: PeopleOutline,
        go: () => void router.push({ name: "users" })
      }
    );
  }
  return items;
});

// Contextual 2nd column appears only where a domain benefits from side navigation.
type SubPanelMode = "none" | "apps" | "root" | "security" | "access";

const subPanelMode = computed<SubPanelMode>(() => {
  if (activeDomain.value === "apps") return "apps";
  if (activeDomain.value === "root") return "root";
  if (activeDomain.value === "security") return "security";
  if (activeDomain.value === "access" && authStore.isAdmin) return "access";
  return "none";
});

const effectiveSubPanelWidth = computed(() =>
  subPanelMode.value === "apps" ? sidebarWidth.value : 236
);

// Dynamic breadcrumbs for the topbar
const breadcrumbs = computed<Array<{ label: string; to?: { name: string } }>>(() => {
  if (route.name === "app-workspace" && typeof route.params.id === "string") {
    const app = appsStore.getById(route.params.id);
    const list: Array<{ label: string; to?: { name: string } }> = [
      { label: "Applications", to: { name: "apps" } }
    ];
    if (app?.group) {
      list.push({ label: app.group });
    }
    list.push({ label: app?.name || route.params.id });
    return list;
  }
  if (route.name === "apps") {
    return [{ label: "Applications" }];
  }
  if (route.name === "root-config") {
    const sec = ROOT_SECTIONS.find((s) => s.id === contextNav.rootSection.value);
    return [
      { label: "Root configuration" },
      ...(contextNav.rootShowAll.value ? [{ label: "All sections" }] : sec ? [{ label: sec.label }] : [])
    ];
  }
  if (route.name === "security" || route.name === "blocked-clients") {
    const subLabel =
      contextNav.securitySection.value === "blocks"
        ? "Active blocklist"
        : contextNav.securitySection.value === "trusted"
          ? "Trusted clients"
          : "Traffic & top clients";
    return [{ label: "Security" }, { label: subLabel }];
  }
  if (route.name === "users") {
    const subLabel =
      contextNav.accessSection.value === "api-keys"
        ? "API keys"
        : contextNav.accessSection.value === "oauth"
          ? "OAuth apps"
          : "Users";
    return [{ label: "Access" }, { label: subLabel }];
  }
  if (route.name === "gateways") return [{ label: "Gateways" }];
  if (route.name === "change-requests") return [{ label: "Change requests" }];
  if (route.name === "profile") return [{ label: "Profile" }];
  return [{ label: "Dashboard" }];
});

const securityNavItems = computed<
  Array<{ id: SecuritySectionId; label: string; sub: string; icon: unknown; badge?: number }>
>(() => [
  {
    id: "overview",
    label: "Traffic & clients",
    sub: "Requests, 403/429 & busiest IPs",
    icon: PulseOutline
  },
  {
    id: "blocks",
    label: "Blocklist (403)",
    sub: "Active blocks, history, kill-switch",
    icon: BanOutline,
    badge: contextNav.securityStats.activeBlocks || undefined
  },
  {
    id: "trusted",
    label: "Trusted clients",
    sub: "Exempt networks & traffic",
    icon: ShieldCheckmarkOutline,
    badge: contextNav.securityStats.trustedCount || undefined
  }
]);

const accessNavItems: Array<{ id: AccessSectionId; label: string; sub: string; icon: unknown }> = [
  { id: "users", label: "Users", sub: "Admins & scoped operators", icon: PeopleOutline },
  { id: "api-keys", label: "API keys", sub: "MCP agents & pulse keys", icon: KeyOutline },
  { id: "oauth", label: "OAuth apps", sub: "Connected MCP clients", icon: LinkOutline }
];

function selectRootSection(id: RootSectionId): void {
  contextNav.setRootSection(id);
  uiStore.closeMobileSidebar();
  if (route.name !== "root-config" || route.query.section !== id) {
    void router.replace({ name: "root-config", query: { section: id } });
  }
}

function selectSecuritySection(id: SecuritySectionId): void {
  contextNav.setSecuritySection(id);
  uiStore.closeMobileSidebar();
  if (id === "blocks" && route.name !== "blocked-clients") {
    void router.push({ name: "blocked-clients" });
  } else if (id !== "blocks") {
    void router.push({ name: "security", query: id === "trusted" ? { tab: "trusted" } : {} });
  }
}

function selectAccessSection(id: AccessSectionId): void {
  contextNav.setAccessSection(id);
  uiStore.closeMobileSidebar();
  void router.replace({ name: "users", query: id === "users" ? {} : { tab: id } });
}

const userMenuOptions = computed<DropdownOption[]>(() => [
  {
    label: `${profileName.value} (${authStore.isAdmin ? "admin" : "user"})`,
    key: "header",
    disabled: true
  },
  { type: "divider", key: "d0" },
  { label: "Profile", key: "profile", icon: () => h(NIcon, null, { default: () => h(PersonOutline) }) },
  { type: "divider", key: "d1" },
  { label: "Log out", key: "logout", icon: () => h(NIcon, null, { default: () => h(LogOutOutline) }) }
]);

function onUserMenuSelect(key: string | number): void {
  if (key === "profile") {
    void router.push({ name: "profile" });
  } else if (key === "logout") {
    confirmAction({
      title: "Log out",
      content: "Log out from the current session?",
      positiveText: "Log out",
      onConfirm: () => {
        authStore.logout();
        void router.push({ name: "login" });
      }
    });
  }
}

// ---- Sidebar resize (apps mode only) --------------------------------------

let resizing = false;
let startX = 0;
let startWidth = 0;

function onMouseMove(event: MouseEvent): void {
  if (!resizing) return;
  uiStore.setSidebarWidth(startWidth + (event.clientX - startX));
}

function stopResize(): void {
  if (!resizing) return;
  resizing = false;
  document.body.style.userSelect = "";
  document.body.style.cursor = "";
  document.removeEventListener("mousemove", onMouseMove);
  document.removeEventListener("mouseup", stopResize);
}

function startResize(event: MouseEvent): void {
  event.preventDefault();
  resizing = true;
  startX = event.clientX;
  startWidth = sidebarWidth.value;
  document.body.style.userSelect = "none";
  document.body.style.cursor = "col-resize";
  document.addEventListener("mousemove", onMouseMove);
  document.addEventListener("mouseup", stopResize);
}

function onGlobalKeydown(event: KeyboardEvent): void {
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
    event.preventDefault();
    uiStore.toggleCommandPalette();
  } else if (event.key === "Escape") {
    uiStore.closeMobileSidebar();
  }
}

watch(
  () => route.fullPath,
  () => uiStore.closeMobileSidebar()
);

watch(
  () => authStore.isAdmin,
  (isAdmin) => {
    if (isAdmin) {
      changeRequestsStore.startPolling();
    } else {
      changeRequestsStore.stopPolling();
    }
  },
  { immediate: true }
);

onMounted(() => {
  void appsStore.ensureLoaded();
  snapshotStore.startPolling();
  document.addEventListener("keydown", onGlobalKeydown);
});

onBeforeUnmount(() => {
  stopResize();
  snapshotStore.stopPolling();
  changeRequestsStore.stopPolling();
  document.removeEventListener("keydown", onGlobalKeydown);
});
</script>

<template>
  <div class="shell">
    <!-- Left Icon Rail (Desktop Studio Dual-Rail) -->
    <aside class="rail" aria-label="Primary navigation">
      <div class="rail__top">
        <RouterLink to="/" class="rail__brand" title="Ruto Admin — Dashboard">
          <BrandLogo compact />
        </RouterLink>

        <nav class="rail__nav">
          <NTooltip
            v-for="item in railItems"
            :key="item.id"
            placement="right"
            :delay="180"
          >
            <template #trigger>
              <button
                type="button"
                class="rail-btn"
                :class="{ 'rail-btn--active': activeDomain === item.id }"
                :aria-label="item.label"
                @click="item.go()"
              >
                <NIcon :component="item.icon as any" :size="20" />
                <span v-if="item.badge" class="rail-btn__badge mono">
                  {{ item.badge > 99 ? "99+" : item.badge }}
                </span>
                <span v-else-if="item.dot" class="rail-btn__dot" :class="`rail-btn__dot--${item.dot}`" />
              </button>
            </template>
            {{ item.label }}
          </NTooltip>
        </nav>
      </div>

      <div class="rail__bottom">
        <NTooltip placement="right" :delay="180">
          <template #trigger>
            <button
              type="button"
              class="rail-btn"
              aria-label="Quick search (⌘K)"
              @click="uiStore.openCommandPalette()"
            >
              <NIcon :component="SearchOutline" :size="19" />
            </button>
          </template>
          Quick search (⌘K)
        </NTooltip>

        <NDropdown
          trigger="click"
          :options="userMenuOptions"
          placement="right-end"
          @select="onUserMenuSelect"
        >
          <button
            type="button"
            class="rail-avatar"
            :title="`${profileName} · ${authStore.isAdmin ? 'admin' : 'user'}`"
          >
            {{ profileInitial }}
          </button>
        </NDropdown>
      </div>
    </aside>

    <!-- Contextual 2nd Column (Desktop + Mobile Slide Drawer) -->
    <aside
      v-if="subPanelMode !== 'none' || mobileSidebarOpen"
      class="subpanel"
      :class="{
        'subpanel--mobile-open': mobileSidebarOpen,
        'subpanel--mobile-only': subPanelMode === 'none'
      }"
      :style="{ width: `${effectiveSubPanelWidth}px` }"
    >
      <!-- Mobile primary nav inside drawer -->
      <div class="mobile-drawer-head">
        <RouterLink to="/" @click="uiStore.closeMobileSidebar()">
          <BrandLogo :size="20" />
        </RouterLink>
      </div>
      <nav class="mobile-nav">
        <button
          v-for="item in railItems"
          :key="item.id"
          type="button"
          class="mobile-nav__btn"
          :class="{ 'mobile-nav__btn--active': activeDomain === item.id }"
          @click="
            item.go();
            uiStore.closeMobileSidebar();
          "
        >
          <NIcon :component="item.icon as any" :size="17" />
          <span class="mobile-nav__label">{{ item.label }}</span>
          <span v-if="item.badge" class="sub-badge sub-badge--warning mono">{{ item.badge }}</span>
        </button>
      </nav>

      <!-- Mode: Applications -->
      <div v-if="subPanelMode === 'apps'" class="subpanel__fill">
        <AppNavSidebar @navigate="uiStore.closeMobileSidebar()" />
      </div>

      <!-- Mode: Root Config Outline -->
      <div v-else-if="subPanelMode === 'root'" class="subpanel__fill sub-menu">
        <div class="sub-menu__head">
          <span class="section-label">Root sections</span>
          <label class="sub-menu__toggle" title="Show all 9 sections stacked on one page">
            <span class="muted">All</span>
            <NSwitch v-model:value="contextNav.rootShowAll.value" size="small" />
          </label>
        </div>
        <NScrollbar class="sub-menu__scroll">
          <div class="sub-menu__list">
            <button
              v-for="sec in ROOT_SECTIONS"
              :key="sec.id"
              type="button"
              class="sub-item"
              :class="{
                'sub-item--active': !contextNav.rootShowAll.value && contextNav.rootSection.value === sec.id
              }"
              @click="selectRootSection(sec.id)"
            >
              <div class="sub-item__top">
                <span class="sub-item__label">{{ sec.label }}</span>
                <span
                  v-if="contextNav.rootDirtySections.value.has(sec.id)"
                  class="sub-item__dirty"
                  title="Unsaved changes"
                />
              </div>
              <span class="sub-item__sub">
                {{ contextNav.rootSummaries[sec.id] || sec.shortDesc }}
              </span>
            </button>
          </div>
        </NScrollbar>
      </div>

      <!-- Mode: Security Hub -->
      <div v-else-if="subPanelMode === 'security'" class="subpanel__fill sub-menu">
        <div class="sub-menu__head">
          <span class="section-label">Security hub</span>
        </div>
        <div class="sub-menu__list">
          <button
            v-for="item in securityNavItems"
            :key="item.id"
            type="button"
            class="sub-item"
            :class="{ 'sub-item--active': contextNav.securitySection.value === item.id }"
            @click="selectSecuritySection(item.id)"
          >
            <div class="sub-item__top">
              <span class="sub-item__icon-label">
                <NIcon :component="item.icon as any" :size="15" />
                <span class="sub-item__label">{{ item.label }}</span>
              </span>
              <span v-if="item.badge" class="sub-badge mono">{{ item.badge }}</span>
            </div>
            <span class="sub-item__sub">{{ item.sub }}</span>
          </button>
        </div>
      </div>

      <!-- Mode: Users & Access -->
      <div v-else-if="subPanelMode === 'access'" class="subpanel__fill sub-menu">
        <div class="sub-menu__head">
          <span class="section-label">Access & keys</span>
        </div>
        <div class="sub-menu__list">
          <button
            v-for="item in accessNavItems"
            :key="item.id"
            type="button"
            class="sub-item"
            :class="{ 'sub-item--active': contextNav.accessSection.value === item.id }"
            @click="selectAccessSection(item.id)"
          >
            <div class="sub-item__top">
              <span class="sub-item__icon-label">
                <NIcon :component="item.icon as any" :size="15" />
                <span class="sub-item__label">{{ item.label }}</span>
              </span>
            </div>
            <span class="sub-item__sub">{{ item.sub }}</span>
          </button>
        </div>
      </div>
    </aside>

    <!-- Drag resizer (only when Apps subpanel is open) -->
    <button
      v-if="subPanelMode === 'apps'"
      class="resize-handle"
      type="button"
      aria-label="Resize sidebar"
      :aria-valuenow="sidebarWidth"
      :aria-valuemin="SIDEBAR_MIN_WIDTH"
      :aria-valuemax="SIDEBAR_MAX_WIDTH"
      @mousedown="startResize"
    />

    <!-- Mobile backdrop -->
    <button
      v-if="mobileSidebarOpen"
      class="scrim"
      type="button"
      aria-label="Close navigation"
      @click="uiStore.closeMobileSidebar()"
    />

    <!-- Right Workspace Column: Slim Topbar + Main Canvas -->
    <div class="workspace-col">
      <header class="topbar">
        <div class="topbar__left">
          <NButton
            class="topbar__menu-btn"
            quaternary
            size="small"
            aria-label="Toggle navigation"
            @click="uiStore.openMobileSidebar()"
          >
            <template #icon><NIcon :component="MenuOutline" /></template>
          </NButton>

          <nav class="breadcrumbs" aria-label="Breadcrumb">
            <template v-for="(crumb, idx) in breadcrumbs" :key="idx">
              <span v-if="idx > 0" class="breadcrumbs__sep">/</span>
              <RouterLink
                v-if="crumb.to && idx < breadcrumbs.length - 1"
                :to="crumb.to"
                class="breadcrumbs__link"
              >
                {{ crumb.label }}
              </RouterLink>
              <span
                v-else
                class="breadcrumbs__item"
                :class="{ 'breadcrumbs__item--current': idx === breadcrumbs.length - 1 }"
              >
                {{ crumb.label }}
              </span>
            </template>
          </nav>
        </div>

        <div class="topbar__right">
          <button
            type="button"
            class="cmd-trigger"
            title="Quick search & commands (⌘K)"
            @click="uiStore.openCommandPalette()"
          >
            <NIcon :component="SearchOutline" :size="14" />
            <span class="cmd-trigger__text">Search…</span>
            <kbd class="cmd-trigger__kbd mono">⌘K</kbd>
          </button>

          <ThemeSwitcher />
          <SnapshotStatusPopover />

          <NDropdown
            trigger="click"
            :options="userMenuOptions"
            placement="bottom-end"
            @select="onUserMenuSelect"
          >
            <button type="button" class="topbar__mobile-avatar" :aria-label="profileName">
              {{ profileInitial }}
            </button>
          </NDropdown>
        </div>
      </header>

      <main class="content">
        <RouterView v-slot="{ Component, route: currentRoute }">
          <Transition name="page" mode="out-in">
            <component :is="Component" :key="currentRoute.path" />
          </Transition>
        </RouterView>
      </main>
    </div>

    <AppFormDrawer />
    <CommandPalette />
  </div>
</template>

<style scoped>
.shell {
  position: relative;
  display: flex;
  height: 100vh;
  height: 100dvh;
  overflow: hidden;
  background: var(--c-bg);
}

/* ---- Left Icon Rail ------------------------------------------------------ */

.rail {
  width: 60px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-between;
  padding: 10px 0 12px;
  background: var(--c-rail-bg);
  border-right: 1px solid var(--c-border);
  z-index: 10;
}

.rail__top,
.rail__bottom {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.rail__brand {
  display: inline-flex;
  margin-bottom: 6px;
}

.rail__nav {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.rail-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border: 1px solid transparent;
  border-radius: 10px;
  background: transparent;
  color: var(--c-text-2);
  cursor: pointer;
  transition: background-color 0.14s ease, color 0.14s ease, border-color 0.14s ease;
}

.rail-btn:hover {
  background: var(--c-hover-strong);
  color: var(--c-text);
}

.rail-btn--active {
  background: var(--c-primary-soft);
  border-color: var(--c-primary-border);
  color: var(--c-primary);
}

.rail-btn__badge {
  position: absolute;
  top: 2px;
  right: 1px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--c-warning);
  color: var(--c-primary-fg);
  font-size: 9.5px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
}

.rail-btn__dot {
  position: absolute;
  top: 7px;
  right: 7px;
  width: 7px;
  height: 7px;
  border-radius: 999px;
  box-shadow: 0 0 0 2px var(--c-rail-bg);
}

.rail-btn__dot--success {
  background: var(--c-success);
}

.rail-btn__dot--warning {
  background: var(--c-warning);
}

.rail-btn__dot--error {
  background: var(--c-error);
}

.rail-avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 999px;
  border: 1px solid var(--c-primary-border);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: transform 0.12s ease, border-color 0.14s ease;
}

.rail-avatar:hover {
  transform: scale(1.04);
  border-color: var(--c-primary);
}

/* ---- Contextual Sub-panel ------------------------------------------------ */

.subpanel {
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  height: 100%;
  background: var(--c-bg-soft);
  border-right: 1px solid var(--c-border);
  overflow: hidden;
}

.subpanel--mobile-only {
  display: none;
}

.subpanel__fill {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.sub-menu {
  padding: 12px 10px;
  gap: 8px;
}

.sub-menu__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 6px 6px;
}

.sub-menu__toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  cursor: pointer;
}

.sub-menu__scroll {
  flex: 1 1 auto;
  min-height: 0;
}

.sub-menu__list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.sub-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: var(--c-text);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.12s ease, border-color 0.12s ease;
}

.sub-item:hover {
  background: var(--c-hover);
}

.sub-item--active {
  background: var(--c-primary-soft);
  border-color: var(--c-primary-border);
}

.sub-item__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.sub-item__icon-label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.sub-item__label {
  font-size: 13px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sub-item--active .sub-item__label,
.sub-item--active .sub-item__icon-label {
  color: var(--c-primary);
}

.sub-item__sub {
  font-size: 11px;
  color: var(--c-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sub-item__dirty {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--c-warning);
  flex-shrink: 0;
}

.sub-badge {
  font-size: 10.5px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--c-surface-2);
  color: var(--c-text-2);
}

.sub-badge--warning {
  background: var(--c-warning-soft);
  color: var(--c-warning);
}

.resize-handle {
  width: 6px;
  margin-left: -3px;
  margin-right: -3px;
  border: none;
  padding: 0;
  background: transparent;
  cursor: col-resize;
  z-index: 6;
  transition: background-color 0.14s ease;
}

.resize-handle:hover,
.resize-handle:focus-visible {
  background: var(--c-primary-soft);
  outline: none;
}

/* ---- Right Workspace Column ---------------------------------------------- */

.workspace-col {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
  height: 100%;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  height: 50px;
  padding: 0 20px;
  flex-shrink: 0;
  background: var(--c-bg-soft);
  border-bottom: 1px solid var(--c-border);
}

.topbar__left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.topbar__menu-btn,
.topbar__mobile-avatar {
  display: none;
}

.breadcrumbs {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  font-size: 13px;
  overflow: hidden;
}

.breadcrumbs__sep {
  color: var(--c-text-3);
}

.breadcrumbs__link {
  color: var(--c-text-3);
  white-space: nowrap;
  transition: color 0.12s ease;
}

.breadcrumbs__link:hover {
  color: var(--c-text);
}

.breadcrumbs__item {
  color: var(--c-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.breadcrumbs__item--current {
  color: var(--c-text);
  font-weight: 600;
}

.topbar__right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.cmd-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 30px;
  padding: 0 8px 0 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-text-3);
  font-size: 12.5px;
  cursor: pointer;
  transition: border-color 0.14s ease, color 0.14s ease, background-color 0.14s ease;
}

.cmd-trigger:hover {
  border-color: var(--c-border-strong);
  color: var(--c-text);
  background: var(--c-surface-2);
}

.cmd-trigger__kbd {
  font-size: 10.5px;
  padding: 1px 5px;
  border-radius: 5px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-text-2);
}

.content {
  flex: 1 1 auto;
  min-width: 0;
  min-height: 0;
  overflow: auto;
}

/* ---- Mobile Drawer ------------------------------------------------------- */

.mobile-drawer-head,
.mobile-nav,
.scrim {
  display: none;
}

@media (max-width: 1024px) {
  .cmd-trigger__text {
    display: none;
  }
}

@media (max-width: 900px) {
  .rail,
  .resize-handle {
    display: none;
  }

  .topbar {
    padding: 0 12px;
  }

  .topbar__menu-btn {
    display: inline-flex;
  }

  .topbar__mobile-avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    border-radius: 999px;
    border: 1px solid var(--c-primary-border);
    background: var(--c-primary-soft);
    color: var(--c-primary);
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .subpanel,
  .subpanel--mobile-only {
    display: flex;
    position: absolute;
    z-index: 30;
    inset: 0 auto 0 0;
    width: min(300px, 84vw) !important;
    transform: translateX(-100%);
    transition: transform 0.2s ease;
    box-shadow: var(--shadow-lg);
  }

  .subpanel--mobile-open {
    transform: translateX(0);
  }

  .mobile-drawer-head {
    display: flex;
    align-items: center;
    height: 50px;
    padding: 0 14px;
    border-bottom: 1px solid var(--c-border);
    flex-shrink: 0;
  }

  .mobile-nav {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 10px 10px 8px;
    border-bottom: 1px solid var(--c-border);
    flex-shrink: 0;
  }

  .mobile-nav__btn {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 8px 10px;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--c-text-2);
    font-size: 13.5px;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
  }

  .mobile-nav__btn:hover {
    background: var(--c-hover);
    color: var(--c-text);
  }

  .mobile-nav__btn--active {
    background: var(--c-primary-soft);
    color: var(--c-primary);
    font-weight: 600;
  }

  .mobile-nav__label {
    flex: 1 1 auto;
  }

  .scrim {
    display: block;
    position: absolute;
    inset: 0;
    z-index: 20;
    border: none;
    background: rgba(0, 0, 0, 0.45);
    cursor: pointer;
  }
}

@media (max-width: 600px) {
  .cmd-trigger {
    display: none;
  }
}
</style>
