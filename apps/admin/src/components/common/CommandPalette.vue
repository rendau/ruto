<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { NIcon, NModal, useMessage } from "naive-ui";
import {
  AddOutline,
  AppsOutline,
  ColorPaletteOutline,
  GitNetworkOutline,
  GitPullRequestOutline,
  GridOutline,
  KeyOutline,
  OptionsOutline,
  PeopleOutline,
  PersonOutline,
  RocketOutline,
  SearchOutline,
  ServerOutline,
  ShieldCheckmarkOutline
} from "@vicons/ionicons5";
import { useAppsStore } from "@/stores/apps";
import { useAuthStore } from "@/stores/auth";
import { useSnapshotStore } from "@/stores/snapshot";
import { useUiStore } from "@/stores/ui";
import { useAppForm } from "@/composables/useAppForm";
import { ROOT_SECTIONS, useContextNav } from "@/composables/useContextNav";
import { useConfirm } from "@/composables/useConfirm";
import { apiErrorMessage } from "@/api/http";
import { THEMES } from "@/theme";

interface PaletteItem {
  id: string;
  group: string;
  label: string;
  meta?: string;
  badge?: string;
  icon: unknown;
  keywords?: string;
  run: () => void;
}

const router = useRouter();
const message = useMessage();
const appsStore = useAppsStore();
const authStore = useAuthStore();
const snapshotStore = useSnapshotStore();
const uiStore = useUiStore();
const appForm = useAppForm();
const contextNav = useContextNav();
const { confirmAction } = useConfirm();

const query = ref("");
const activeIndex = ref(0);
const inputRef = ref<HTMLInputElement | null>(null);

function close(): void {
  uiStore.closeCommandPalette();
}

function triggerDeploy(): void {
  close();
  confirmAction({
    title: "Deploy snapshot",
    content: "Push the latest configuration snapshot to all gateways?",
    positiveText: "Deploy",
    onConfirm: async () => {
      try {
        await snapshotStore.deploy();
        message.success("Deploy started");
      } catch (error) {
        message.error(apiErrorMessage(error, "Unable to start deploy"));
      }
    }
  });
}

const allItems = computed<PaletteItem[]>(() => {
  const items: PaletteItem[] = [];

  // Applications
  for (const app of appsStore.apps) {
    items.push({
      id: `app:${app.id}`,
      group: "Applications",
      label: app.name || app.id,
      meta: [app.group, app.path_prefix || "/", app.backend?.url].filter(Boolean).join(" · "),
      badge: app.active ? (app.backend?.grpc_url ? "gRPC" : undefined) : "off",
      icon: AppsOutline,
      keywords: `${app.id} ${app.name} ${app.path_prefix} ${app.group} ${app.backend?.url || ""}`,
      run: () => {
        close();
        void router.push({ name: "app-workspace", params: { id: app.id } });
      }
    });
  }

  // Cached endpoints across opened apps
  for (const [appId, endpoints] of Object.entries(contextNav.endpointsByApp)) {
    const app = appsStore.getById(appId);
    const appLabel = app?.name || appId;
    for (const ep of endpoints) {
      const epPath = ep.type === "grpc" ? ep.grpc.path : ep.http.path;
      const epMethod = ep.type === "grpc" ? "gRPC" : ep.http.method;
      items.push({
        id: `ep:${ep.id}`,
        group: "Endpoints",
        label: `${epMethod} ${epPath}`,
        meta: appLabel,
        badge: ep.active ? undefined : "off",
        icon: GitNetworkOutline,
        keywords: `${ep.id} ${epMethod} ${epPath} ${ep.grpc.service} ${ep.grpc.method} ${appLabel}`,
        run: () => {
          close();
          void router.push({
            name: "app-workspace",
            params: { id: appId },
            query: { endpoint: ep.id }
          });
        }
      });
    }
  }

  // Navigation
  items.push(
    {
      id: "nav:dashboard",
      group: "Navigation",
      label: "Dashboard",
      meta: "Control plane overview",
      icon: GridOutline,
      run: () => {
        close();
        void router.push({ name: "dashboard" });
      }
    },
    {
      id: "nav:gateways",
      group: "Navigation",
      label: "Gateways",
      meta: `${snapshotStore.onlineCount}/${snapshotStore.gatewaysTotal} online`,
      icon: ServerOutline,
      run: () => {
        close();
        void router.push({ name: "gateways" });
      }
    },
    {
      id: "nav:security",
      group: "Navigation",
      label: "Security & Traffic",
      meta: "Client stats, rate-limit hits, blocks",
      icon: ShieldCheckmarkOutline,
      run: () => {
        close();
        contextNav.setSecuritySection("overview");
        void router.push({ name: "security" });
      }
    },
    {
      id: "nav:blocked",
      group: "Navigation",
      label: "Blocked Clients (403 Blocklist)",
      meta: "Active IP blocks, history, agent kill-switch",
      icon: ShieldCheckmarkOutline,
      run: () => {
        close();
        contextNav.setSecuritySection("blocks");
        void router.push({ name: "blocked-clients" });
      }
    }
  );

  if (authStore.isAdmin) {
    items.push(
      {
        id: "nav:cr",
        group: "Navigation",
        label: "Change Requests",
        meta: "MCP agent proposals",
        icon: GitPullRequestOutline,
        run: () => {
          close();
          void router.push({ name: "change-requests" });
        }
      },
      {
        id: "nav:users",
        group: "Navigation",
        label: "Users & Access",
        meta: "Accounts and permissions",
        icon: PeopleOutline,
        run: () => {
          close();
          contextNav.setAccessSection("users");
          void router.push({ name: "users" });
        }
      },
      {
        id: "nav:api-keys",
        group: "Navigation",
        label: "API Keys (MCP & Pulse)",
        meta: "Manage agent access keys",
        icon: KeyOutline,
        run: () => {
          close();
          contextNav.setAccessSection("api-keys");
          void router.push({ name: "users", query: { tab: "api-keys" } });
        }
      }
    );
  }

  items.push({
    id: "nav:profile",
    group: "Navigation",
    label: "Profile",
    meta: "Account settings & password",
    icon: PersonOutline,
    run: () => {
      close();
      void router.push({ name: "profile" });
    }
  });

  // Root config sections
  for (const sec of ROOT_SECTIONS) {
    items.push({
      id: `root:${sec.id}`,
      group: "Root Configuration",
      label: `Root → ${sec.label}`,
      meta: sec.shortDesc,
      icon: OptionsOutline,
      keywords: `root config ${sec.label} ${sec.shortDesc}`,
      run: () => {
        close();
        contextNav.setRootSection(sec.id);
        void router.push({ name: "root-config", query: { section: sec.id } });
      }
    });
  }

  // Quick actions
  if (authStore.canDeploy) {
    items.push({
      id: "act:deploy",
      group: "Actions",
      label: "Deploy snapshot",
      meta: "Publish configuration to all gateways",
      icon: RocketOutline,
      run: triggerDeploy
    });
  }

  if (authStore.isAdmin) {
    items.push({
      id: "act:new-app",
      group: "Actions",
      label: "New application",
      meta: "Register a backend service",
      icon: AddOutline,
      run: () => {
        close();
        appForm.open(null);
      }
    });
  }

  // Themes
  for (const preset of THEMES) {
    items.push({
      id: `theme:${preset.id}`,
      group: "Appearance",
      label: `Theme: ${preset.name}`,
      meta: preset.tagline,
      badge: uiStore.themeId === preset.id ? "active" : undefined,
      icon: ColorPaletteOutline,
      keywords: `theme color light dark ${preset.name} ${preset.tagline}`,
      run: () => {
        uiStore.setTheme(preset.id);
        close();
      }
    });
  }

  return items;
});

const filtered = computed<PaletteItem[]>(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) {
    // Show concise top items before typing so the palette feels fast and focused.
    return allItems.value.filter(
      (item) =>
        item.group === "Applications" ||
        item.group === "Navigation" ||
        item.group === "Actions"
    ).slice(0, 14);
  }
  return allItems.value
    .filter((item) => {
      const hay = `${item.label} ${item.meta || ""} ${item.group} ${item.keywords || ""}`.toLowerCase();
      return hay.includes(q);
    })
    .slice(0, 20);
});

watch(filtered, () => {
  activeIndex.value = 0;
});

watch(
  () => uiStore.commandPaletteOpen,
  (open) => {
    if (!open) return;
    query.value = "";
    activeIndex.value = 0;
    void appsStore.ensureLoaded();
    void nextTick(() => inputRef.value?.focus());
  }
);

function onKeydown(event: KeyboardEvent): void {
  const list = filtered.value;
  if (!list.length) return;
  if (event.key === "ArrowDown") {
    event.preventDefault();
    activeIndex.value = (activeIndex.value + 1) % list.length;
  } else if (event.key === "ArrowUp") {
    event.preventDefault();
    activeIndex.value = (activeIndex.value - 1 + list.length) % list.length;
  } else if (event.key === "Enter") {
    event.preventDefault();
    list[activeIndex.value]?.run();
  }
}
</script>

<template>
  <NModal
    :show="uiStore.commandPaletteOpen"
    transform-origin="center"
    @update:show="(v: boolean) => (v ? uiStore.openCommandPalette() : close())"
  >
    <div class="cmd" @keydown="onKeydown">
      <div class="cmd__head">
        <NIcon :component="SearchOutline" :size="18" class="cmd__search-icon" />
        <input
          ref="inputRef"
          v-model="query"
          type="text"
          class="cmd__input"
          placeholder="Jump to application, endpoint, Root section, theme, or action…"
        />
        <kbd class="cmd__kbd">ESC</kbd>
      </div>

      <div class="cmd__body">
        <template v-if="filtered.length">
          <button
            v-for="(item, idx) in filtered"
            :key="item.id"
            type="button"
            class="cmd__row"
            :class="{ 'cmd__row--active': idx === activeIndex }"
            @mouseenter="activeIndex = idx"
            @click="item.run()"
          >
            <span class="cmd__row-left">
              <NIcon :component="item.icon as any" :size="16" class="cmd__row-icon" />
              <span class="cmd__row-text">
                <span class="cmd__row-label">{{ item.label }}</span>
                <span v-if="item.meta" class="cmd__row-meta muted">{{ item.meta }}</span>
              </span>
            </span>
            <span class="cmd__row-right">
              <span v-if="item.badge" class="cmd__badge">{{ item.badge }}</span>
              <span class="cmd__group">{{ item.group }}</span>
            </span>
          </button>
        </template>
        <div v-else class="cmd__empty muted">No matching applications, endpoints, or actions.</div>
      </div>

      <div class="cmd__foot muted">
        <span>Navigate with ↑↓ · Enter to open</span>
        <span class="mono">⌘K / Ctrl+K</span>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.cmd {
  width: min(600px, calc(100vw - 32px));
  margin-top: -12vh;
  border-radius: 14px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-surface);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.cmd__head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 13px 16px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-surface);
}

.cmd__search-icon {
  color: var(--c-text-3);
  flex-shrink: 0;
}

.cmd__input {
  flex: 1 1 auto;
  min-width: 0;
  border: none;
  background: transparent;
  color: var(--c-text);
  font-size: 14.5px;
  font-family: inherit;
  outline: none;
}

.cmd__input::placeholder {
  color: var(--c-text-3);
}

.cmd__kbd {
  font-family: var(--font-mono);
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 5px;
  border: 1px solid var(--c-border-strong);
  background: var(--c-surface-2);
  color: var(--c-text-3);
}

.cmd__body {
  max-height: 380px;
  overflow-y: auto;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.cmd__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  padding: 9px 11px;
  border: none;
  border-radius: 9px;
  background: transparent;
  color: var(--c-text);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.1s ease;
}

.cmd__row--active {
  background: var(--c-primary-soft);
}

.cmd__row-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1 1 auto;
}

.cmd__row-icon {
  color: var(--c-text-3);
  flex-shrink: 0;
}

.cmd__row--active .cmd__row-icon {
  color: var(--c-primary);
}

.cmd__row-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.cmd__row-label {
  font-size: 13.5px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cmd__row-meta {
  font-size: 11.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cmd__row-right {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.cmd__badge {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--c-surface-2);
  border: 1px solid var(--c-border);
  color: var(--c-text-2);
}

.cmd__group {
  font-size: 11px;
  color: var(--c-text-3);
}

.cmd__empty {
  padding: 28px 16px;
  text-align: center;
  font-size: 13px;
}

.cmd__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 14px;
  border-top: 1px solid var(--c-border);
  background: var(--c-surface-2);
  font-size: 11.5px;
}
</style>
