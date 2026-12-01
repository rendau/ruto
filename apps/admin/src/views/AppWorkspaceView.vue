<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  NButton,
  NCheckbox,
  NIcon,
  NInput,
  NPopover,
  NSelect,
  NSpin,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  useMessage
} from "naive-ui";
import {
  AddOutline,
  ClipboardOutline,
  CreateOutline,
  FilterOutline,
  FlashOutline,
  LockClosedOutline,
  LockOpenOutline,
  PauseOutline,
  PlayOutline,
  SearchOutline,
  TerminalOutline,
  TrashOutline
} from "@vicons/ionicons5";
import { deleteApp, getApp, getAppInterpolate, updateApp } from "@/api/app";
import { deleteEndpoint, listEndpoints, updateEndpoint } from "@/api/endpoint";
import { getAppEndpointsRps, getMonitoringStatus } from "@/api/monitoring";
import { apiErrorMessage } from "@/api/http";
import { variablesToArray } from "@/api/normalize";
import { hasCompressionOverrides, hasRateLimitOverrides } from "@/lib/entities";
import { useAppsStore } from "@/stores/apps";
import { useRootStore } from "@/stores/root";
import { useSnapshotStore } from "@/stores/snapshot";
import { useAppForm } from "@/composables/useAppForm";
import { useConfirm } from "@/composables/useConfirm";
import { useContextNav } from "@/composables/useContextNav";
import { useDeployPrompt } from "@/composables/useDeployPrompt";
import { useAuthStore } from "@/stores/auth";
import { HTTP_METHOD_OPTIONS } from "@/constants/enums";
import { joinPath, joinUrl, stripScheme } from "@/lib/format";
import { hasWildcard } from "@/lib/endpointPath";
import PageContainer from "@/components/common/PageContainer.vue";
import SectionCard from "@/components/common/SectionCard.vue";
import EmptyState from "@/components/common/EmptyState.vue";
import StatusTag from "@/components/common/StatusTag.vue";
import MethodBadge from "@/components/common/MethodBadge.vue";
import CopyText from "@/components/common/CopyText.vue";
import KeyValueGrid from "@/components/common/KeyValueGrid.vue";
import SwitchField from "@/components/common/SwitchField.vue";
import AuthSummary from "@/components/display/AuthSummary.vue";
import CompressionSummary from "@/components/display/CompressionSummary.vue";
import LoggingSummary from "@/components/display/LoggingSummary.vue";
import RateLimitSummary from "@/components/display/RateLimitSummary.vue";
import EndpointFormDrawer from "@/components/endpoint/EndpointFormDrawer.vue";
import EndpointDetailDrawer from "@/components/endpoint/EndpointDetailDrawer.vue";
import EndpointTestPanel from "@/components/endpoint/EndpointTestPanel.vue";
import SwaggerSyncPanel from "@/components/endpoint/SwaggerSyncPanel.vue";
import SeenPathsPanel from "@/components/endpoint/SeenPathsPanel.vue";
import GrpcReflectionPanel from "@/components/endpoint/GrpcReflectionPanel.vue";
import GrpcInstructionPanel from "@/components/endpoint/GrpcInstructionPanel.vue";
import EndpointImportPanel from "@/components/endpoint/EndpointImportPanel.vue";
import TrafficPanel from "@/components/monitoring/TrafficPanel.vue";
import SparklineChart from "@/components/monitoring/SparklineChart.vue";
import type { AppMain, EndpointMain, MonitoringStatus, MonitoringValuePoint } from "@/api/types";

const route = useRoute();
const router = useRouter();
const message = useMessage();
const appsStore = useAppsStore();
const rootStore = useRootStore();
const snapshotStore = useSnapshotStore();
const authStore = useAuthStore();
const appForm = useAppForm();
const contextNav = useContextNav();
const { notifySaved } = useDeployPrompt();
const { confirmDelete } = useConfirm();

const appId = computed(() => (typeof route.params.id === "string" ? route.params.id : ""));
const canEdit = computed(() => authStore.canManageApp(appId.value));

const app = ref<AppMain | null>(null);
const endpoints = ref<EndpointMain[]>([]);
const loadingApp = ref(false);
const loadingEndpoints = ref(false);
const togglingApp = ref(false);

const activeTab = ref<"endpoints" | "config" | "traffic">("endpoints");

const interpolatedApp = ref<AppMain | null>(null);
const showInterpolatedVars = ref(false);

const monitoringStatus = ref<MonitoringStatus | null>(null);
const endpointsRps = ref<Record<string, MonitoringValuePoint[]>>({});

const appMetricsAvailable = computed(
  () =>
    Boolean(monitoringStatus.value?.metrics_enabled) &&
    Boolean(app.value) &&
    !app.value?.exclude_from_metrics
);

const protocol = ref<"http" | "grpc">("http");
const filters = reactive({
  search: "",
  method: null as string | null,
  status: "all",
  auth: "all",
  slash: "all"
});

// Bulk selection for endpoints
const selectedIds = ref<Set<string>>(new Set());
const bulkBusy = ref(false);

// Endpoint drawers/panels
const showForm = ref(false);
const editingEndpoint = ref<EndpointMain | null>(null);
const formPrefill = ref<Partial<EndpointMain> | null>(null);
const showDetail = ref(false);
const detailId = ref<string | null>(null);
const showTest = ref(false);
const testEndpoint = ref<EndpointMain | null>(null);
const showSwagger = ref(false);
const showSeenPaths = ref(false);
const showGrpcReflection = ref(false);
const showGrpcInstruction = ref(false);
const showImport = ref(false);

const hasWildcardEndpoint = computed(() =>
  endpoints.value.some((item) => item.type === "http" && item.http.path.includes("*"))
);

function allowsTrailingSlash(endpoint: EndpointMain): boolean {
  return endpoint.type === "http" && endpoint.allow_trailing_slash && !hasWildcard(endpoint.http.path);
}

const hasGrpc = computed(() => Boolean(app.value?.backend?.grpc_url?.trim()));
const httpCount = computed(() => endpoints.value.filter((e) => e.type === "http").length);
const grpcCount = computed(() => endpoints.value.filter((e) => e.type === "grpc").length);
const showGrpcTab = computed(() => hasGrpc.value || grpcCount.value > 0);

const publicBase = computed(() => {
  if (!app.value) return "";
  const path = joinPath(app.value.path_prefix);
  return rootStore.baseUrl ? joinUrl(rootStore.baseUrl, path) : path;
});

const previewVariables = computed(() => {
  const source = showInterpolatedVars.value ? interpolatedApp.value : app.value;
  return source?.variables ?? [];
});

// Compact summary chips for the Effective Policies Ribbon above tabs
const policyChips = computed(() => {
  const current = app.value;
  if (!current) return [];
  const chips: Array<{ section: string; label: string; value: string; tone?: "primary" | "warning" | "muted" }> = [];

  if (!current.auth.enabled) {
    chips.push({ section: "auth", label: "Auth", value: "Disabled (public)", tone: "warning" });
  } else if (current.auth.methods.length) {
    const types = Array.from(
      new Set(
        current.auth.methods.flatMap((m) => [
          ...(m.jwt ? ["JWT"] : []),
          ...(m.api_key ? ["API Key"] : []),
          ...(m.basic ? ["Basic"] : []),
          ...(m.ip_validation ? ["IP"] : [])
        ])
      )
    );
    chips.push({
      section: "auth",
      label: "Auth",
      value: `${types.join(" + ") || "Custom"} (${current.auth.mode})`,
      tone: "primary"
    });
  } else {
    chips.push({
      section: "auth",
      label: "Auth",
      value: current.auth.mode === "replace" ? "Replace (none)" : "Inherited",
      tone: "muted"
    });
  }

  const rlRules = current.rate_limit.rules.length;
  chips.push({
    section: "rate-limit",
    label: "Rate limit",
    value: rlRules
      ? `${rlRules} rule${rlRules === 1 ? "" : "s"} (${current.rate_limit.mode})`
      : hasRateLimitOverrides(current.rate_limit)
        ? current.rate_limit.mode
        : "Inherited",
    tone: rlRules ? "primary" : "muted"
  });

  const lg = current.logging;
  const lgOverridden = lg.level !== "" || lg.mode !== "extend" || lg.headers || lg.query_params || lg.req_body || lg.resp_body;
  chips.push({
    section: "logging",
    label: "Logging",
    value: lgOverridden ? lg.level || lg.mode : "Inherited",
    tone: lgOverridden ? "primary" : "muted"
  });

  chips.push({
    section: "compression",
    label: "Compression",
    value: hasCompressionOverrides(current.compression) ? current.compression.response || "Custom" : "Inherited",
    tone: hasCompressionOverrides(current.compression) ? "primary" : "muted"
  });

  chips.push({
    section: "variables",
    label: "Vars",
    value: current.variables.length ? String(current.variables.length) : "0",
    tone: current.variables.length ? "primary" : "muted"
  });

  return chips;
});

function endpointPolicyBadges(ep: EndpointMain): Array<{ text: string; tone?: "warn" | "info" }> {
  const badges: Array<{ text: string; tone?: "warn" | "info" }> = [];
  if (!ep.auth.enabled) {
    badges.push({ text: "public", tone: "warn" });
  } else if (ep.auth.methods.length) {
    const names = Array.from(
      new Set(
        ep.auth.methods.flatMap((m) => [
          ...(m.jwt ? [m.jwt.provider ? `JWT:${m.jwt.provider}` : "JWT"] : []),
          ...(m.api_key ? ["Key"] : []),
          ...(m.basic ? ["Basic"] : []),
          ...(m.ip_validation ? ["IP"] : [])
        ])
      )
    );
    if (names.length) badges.push({ text: names.join("+"), tone: "info" });
  }
  if (ep.type === "http" && (ep.cache.server.enabled || ep.cache.browser.enabled)) {
    badges.push({ text: ep.cache.server.enabled ? `cache ${ep.cache.server.ttl}s` : "browser cache" });
  }
  if (ep.rate_limit.rules.length) {
    badges.push({ text: `RL ${ep.rate_limit.rules.length}` });
  }
  if (ep.transform.request || ep.transform.response) {
    badges.push({ text: "JS", tone: "info" });
  }
  if (ep.backend.custom_path) {
    badges.push({ text: "rewrite" });
  }
  if (ep.type === "http" && hasWildcard(ep.http.path)) {
    badges.push({ text: ep.track_paths ? "wildcard · tracked" : "wildcard" });
  }
  return badges;
}

const endpointPath = (endpoint: EndpointMain): string =>
  endpoint.type === "grpc" ? endpoint.grpc.path : endpoint.http.path;

const filteredEndpoints = computed(() => {
  const search = filters.search.trim().toLowerCase();
  const filtered = endpoints.value.filter((endpoint) => {
    if (endpoint.type !== protocol.value) return false;
    if (filters.status === "active" && !endpoint.active) return false;
    if (filters.status === "inactive" && endpoint.active) return false;
    if (filters.auth === "protected" && !endpoint.auth.enabled) return false;
    if (filters.auth === "public" && endpoint.auth.enabled) return false;
    if (protocol.value === "http" && filters.method && endpoint.http.method !== filters.method) {
      return false;
    }
    if (protocol.value === "http" && filters.slash !== "all") {
      if ((filters.slash === "allowed") !== allowsTrailingSlash(endpoint)) return false;
    }
    if (search) {
      const haystack = [
        endpoint.id,
        endpoint.http.path,
        endpoint.http.method,
        endpoint.grpc.service,
        endpoint.grpc.method,
        endpoint.grpc.path,
        endpoint.backend.custom_path
      ]
        .join(" ")
        .toLowerCase();
      if (!haystack.includes(search)) return false;
    }
    return true;
  });
  return filtered.sort((a, b) =>
    endpointPath(a).localeCompare(endpointPath(b), undefined, { numeric: true })
  );
});

const activeExtraFiltersCount = computed(() => (filters.slash !== "all" ? 1 : 0));

const allFilteredSelected = computed(
  () =>
    filteredEndpoints.value.length > 0 &&
    filteredEndpoints.value.every((ep) => selectedIds.value.has(ep.id))
);

const someFilteredSelected = computed(
  () =>
    !allFilteredSelected.value &&
    filteredEndpoints.value.some((ep) => selectedIds.value.has(ep.id))
);

const statusOptions = [
  { label: "All status", value: "all" },
  { label: "Active", value: "active" },
  { label: "Inactive", value: "inactive" }
];
const slashOptions = [
  { label: "Any trailing slash", value: "all" },
  { label: "Trailing / allowed", value: "allowed" },
  { label: "No trailing /", value: "not_allowed" }
];
const authOptions = [
  { label: "Any auth", value: "all" },
  { label: "Protected", value: "protected" },
  { label: "Public", value: "public" }
];

function toItems(record: Record<string, string>) {
  return variablesToArray(record);
}

function toggleSelectEndpoint(id: string): void {
  const next = new Set(selectedIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  selectedIds.value = next;
}

function toggleSelectAllFiltered(): void {
  const next = new Set(selectedIds.value);
  if (allFilteredSelected.value) {
    for (const ep of filteredEndpoints.value) next.delete(ep.id);
  } else {
    for (const ep of filteredEndpoints.value) next.add(ep.id);
  }
  selectedIds.value = next;
}

function clearSelection(): void {
  selectedIds.value = new Set();
}

async function bulkSetActive(active: boolean): Promise<void> {
  const targets = endpoints.value.filter(
    (ep) => selectedIds.value.has(ep.id) && ep.active !== active
  );
  if (!targets.length) {
    clearSelection();
    return;
  }
  bulkBusy.value = true;
  let updated = 0;
  try {
    for (const ep of targets) {
      await updateEndpoint({ ...ep, active });
      updated += 1;
    }
    notifySaved(`${updated} endpoint(s) ${active ? "activated" : "deactivated"}`);
    clearSelection();
    await loadEndpoints();
  } catch (error) {
    if (updated > 0) snapshotStore.markPendingChanges();
    message.error(apiErrorMessage(error, `Updated ${updated} endpoint(s), then failed`));
    await loadEndpoints();
  } finally {
    bulkBusy.value = false;
  }
}

function bulkDelete(): void {
  const targets = endpoints.value.filter((ep) => selectedIds.value.has(ep.id));
  if (!targets.length) return;
  confirmDelete({
    title: `Delete ${targets.length} endpoint(s)`,
    content: `Permanently delete ${targets.length} selected endpoint(s)? This cannot be undone.`,
    onConfirm: async () => {
      bulkBusy.value = true;
      let deleted = 0;
      try {
        for (const ep of targets) {
          await deleteEndpoint(ep.id);
          deleted += 1;
        }
        notifySaved(`Deleted ${deleted} endpoint(s)`);
        clearSelection();
        await loadEndpoints();
      } catch (error) {
        if (deleted > 0) snapshotStore.markPendingChanges();
        message.error(apiErrorMessage(error, `Deleted ${deleted} endpoint(s), then failed`));
        await loadEndpoints();
      } finally {
        bulkBusy.value = false;
      }
    }
  });
}

async function loadApp(): Promise<void> {
  if (!appId.value) {
    app.value = null;
    return;
  }
  loadingApp.value = true;
  interpolatedApp.value = null;
  showInterpolatedVars.value = false;
  try {
    app.value = await getApp(appId.value);
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to load application"));
    app.value = null;
  } finally {
    loadingApp.value = false;
  }
}

async function loadEndpoints(): Promise<void> {
  if (!appId.value) {
    endpoints.value = [];
    return;
  }
  loadingEndpoints.value = true;
  clearSelection();
  try {
    const rep = await listEndpoints({ app_id: appId.value });
    endpoints.value = rep.results ?? [];
    contextNav.cacheAppEndpoints(appId.value, endpoints.value);
    maybeOpenQueryEndpoint();
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to load endpoints"));
  } finally {
    loadingEndpoints.value = false;
  }
}

function maybeOpenQueryEndpoint(): void {
  const epId = typeof route.query.endpoint === "string" ? route.query.endpoint : "";
  if (!epId) return;
  const match = endpoints.value.find((item) => item.id === epId);
  if (match) {
    protocol.value = match.type;
    activeTab.value = "endpoints";
    openDetail(match);
    void router.replace({ name: "app-workspace", params: { id: appId.value } });
  }
}

async function loadEndpointsRps(): Promise<void> {
  if (!appId.value || !monitoringStatus.value?.metrics_enabled) {
    endpointsRps.value = {};
    return;
  }
  try {
    const rep = await getAppEndpointsRps(appId.value, 3600);
    endpointsRps.value = Object.fromEntries(
      (rep.results ?? []).map((item) => [item.endpoint_id, item.points])
    );
  } catch {
    endpointsRps.value = {};
  }
}

function endpointRps(id: string): number | null {
  const points = endpointsRps.value[id];
  const last = points?.[points.length - 1];
  return last ? last.value : null;
}

function formatRowRps(value: number): string {
  if (value >= 100) return value.toFixed(0);
  if (value >= 10) return value.toFixed(1);
  return value.toFixed(2);
}

async function loadAll(): Promise<void> {
  await Promise.all([loadApp(), loadEndpoints()]);
  void rootStore.ensureLoaded();
  void loadEndpointsRps();
}

watch(showInterpolatedVars, async (value) => {
  if (value && !interpolatedApp.value && app.value) {
    try {
      interpolatedApp.value = await getAppInterpolate({ id: app.value.id, variables: [] });
    } catch (error) {
      message.error(apiErrorMessage(error, "Failed to interpolate"));
      showInterpolatedVars.value = false;
    }
  }
});

// ---- App actions ----------------------------------------------------------

async function toggleApp(): Promise<void> {
  if (!app.value) return;
  togglingApp.value = true;
  try {
    await updateApp({ ...app.value, active: !app.value.active });
    notifySaved(app.value.active ? "Application deactivated" : "Application activated");
    await loadApp();
    void appsStore.refresh();
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to update application"));
  } finally {
    togglingApp.value = false;
  }
}

function editSection(section: string): void {
  if (!app.value) return;
  if (canEdit.value) {
    appForm.open(app.value, section);
  } else {
    activeTab.value = "config";
  }
}

function removeApp(): void {
  const current = app.value;
  if (!current) return;
  confirmDelete({
    content: `Delete application "${current.name || current.id}" and all its endpoints? This cannot be undone.`,
    onConfirm: async () => {
      try {
        await deleteApp(current.id);
        notifySaved("Application deleted");
        await appsStore.refresh();
        void router.push({ name: "apps" });
      } catch (error) {
        message.error(apiErrorMessage(error, "Failed to delete application"));
      }
    }
  });
}

// ---- Endpoint actions -----------------------------------------------------

function openCreate(): void {
  editingEndpoint.value = null;
  formPrefill.value = protocol.value === "grpc" ? { type: "grpc" } : { type: "http" };
  showForm.value = true;
}

function openCreateFromSeenPath(prefill: Partial<EndpointMain>): void {
  editingEndpoint.value = null;
  formPrefill.value = prefill;
  showForm.value = true;
}

function openEdit(endpoint: EndpointMain): void {
  editingEndpoint.value = endpoint;
  formPrefill.value = null;
  showForm.value = true;
}

function openDetail(endpoint: EndpointMain): void {
  detailId.value = endpoint.id;
  showDetail.value = true;
}

function openTest(endpoint: EndpointMain): void {
  testEndpoint.value = endpoint;
  showTest.value = true;
}

function confirmDeleteEndpoint(endpoint: EndpointMain): void {
  confirmDelete({
    content: `Delete endpoint "${endpoint.id}"? This cannot be undone.`,
    onConfirm: async () => {
      try {
        await deleteEndpoint(endpoint.id);
        notifySaved("Endpoint deleted");
        await loadEndpoints();
      } catch (error) {
        message.error(apiErrorMessage(error, "Failed to delete endpoint"));
      }
    }
  });
}

function onDetailEdit(endpoint: EndpointMain): void {
  showDetail.value = false;
  openEdit(endpoint);
}

function onAppSaved(event: Event): void {
  const detail = (event as CustomEvent<{ id: string }>).detail;
  if (detail?.id === appId.value) {
    void loadApp();
  }
}

watch(
  () => route.params.id,
  () => {
    activeTab.value = "endpoints";
    void loadAll();
  }
);

watch(
  () => route.query.endpoint,
  () => maybeOpenQueryEndpoint()
);

watch(showGrpcTab, (value) => {
  if (!value && protocol.value === "grpc") {
    protocol.value = "http";
  }
});

watch(appMetricsAvailable, (avail) => {
  if (!avail && activeTab.value === "traffic") {
    activeTab.value = "endpoints";
  }
});

onMounted(async () => {
  void appsStore.ensureLoaded();
  void loadAll();
  window.addEventListener("app:saved", onAppSaved);
  try {
    monitoringStatus.value = await getMonitoringStatus();
  } catch {
    monitoringStatus.value = null;
  }
  void loadEndpointsRps();
});

onBeforeUnmount(() => {
  window.removeEventListener("app:saved", onAppSaved);
});
</script>

<template>
  <PageContainer :width="1280">
    <!-- /apps landing directory when no app is selected -->
    <template v-if="!appId">
      <div class="dir-head">
        <div>
          <h1 class="app-head__title">Applications</h1>
          <p class="dir-head__sub muted">
            Pick an application from the left panel or browse below
          </p>
        </div>
        <NButton v-if="authStore.isAdmin" type="primary" @click="appForm.open(null)">
          <template #icon><NIcon :component="AddOutline" /></template>
          New application
        </NButton>
      </div>

      <div v-if="appsStore.apps.length" class="dir-grid">
        <RouterLink
          v-for="item in appsStore.apps"
          :key="item.id"
          :to="{ name: 'app-workspace', params: { id: item.id } }"
          class="dir-card"
          :class="{ 'dir-card--inactive': !item.active }"
        >
          <div class="dir-card__top">
            <span class="dir-card__name">{{ item.name || item.id }}</span>
            <div class="dir-card__tags">
              <NTag v-if="item.group" size="tiny" :bordered="false">{{ item.group }}</NTag>
              <StatusTag :active="item.active" />
            </div>
          </div>
          <div class="dir-card__route mono">
            <span>{{ item.path_prefix || "/" }}</span>
            <span class="muted">→</span>
            <span class="muted">{{ stripScheme(item.backend?.url) || "—" }}</span>
          </div>
        </RouterLink>
      </div>

      <EmptyState
        v-else
        description="No applications registered yet."
      >
        <NButton v-if="authStore.isAdmin" type="primary" @click="appForm.open(null)">
          <template #icon><NIcon :component="AddOutline" /></template>
          Create the first application
        </NButton>
      </EmptyState>
    </template>

    <template v-else>
      <NSpin :show="loadingApp">
        <div v-if="app" class="workspace">
          <!-- Compact App Header -->
          <div class="app-head">
            <div class="app-head__main">
              <div class="app-head__title-row">
                <h1 class="app-head__title">{{ app.name || app.id }}</h1>
                <NTag v-if="app.group" size="small" :bordered="false" class="group-tag">
                  {{ app.group }}
                </NTag>
                <StatusTag :active="app.active" />
                <NTag v-if="hasGrpc" size="small" :bordered="false" class="grpc-tag">gRPC</NTag>
                <NTag v-if="!canEdit" size="small" :bordered="false" class="readonly-tag">
                  Read-only
                </NTag>
              </div>
              <div class="app-head__meta">
                <CopyText :value="publicBase" label="Public URL" />
                <span class="app-head__arrow">→</span>
                <CopyText :value="app.backend.url" label="Backend URL" />
                <span class="app-head__divider">·</span>
                <span class="mono app-head__id">{{ app.id }}</span>
              </div>
            </div>
            <div v-if="canEdit || hasGrpc" class="app-head__actions">
              <label v-if="canEdit" class="switch-field">
                <NSwitch
                  :value="app.active"
                  :loading="togglingApp"
                  size="small"
                  @update:value="toggleApp"
                />
                <span class="switch-field__label">Active</span>
              </label>
              <NButton v-if="canEdit" secondary @click="appForm.open(app)">
                <template #icon><NIcon :component="CreateOutline" /></template>
                Edit
              </NButton>
              <NButton v-if="hasGrpc" secondary @click="showGrpcInstruction = true">
                <template #icon><NIcon :component="TerminalOutline" /></template>
                Connect
              </NButton>
              <NButton
                v-if="canEdit"
                class="danger-icon-button"
                type="error"
                tertiary
                title="Delete application"
                @click="removeApp"
              >
                <template #icon><NIcon :component="TrashOutline" /></template>
              </NButton>
            </div>
          </div>

          <!-- Compact Effective Policies Ribbon (replaces the 600px config wall above endpoints) -->
          <div class="policy-ribbon">
            <span class="policy-ribbon__title">Policies</span>
            <button
              v-for="chip in policyChips"
              :key="chip.section"
              type="button"
              class="policy-chip"
              :class="chip.tone ? `policy-chip--${chip.tone}` : ''"
              :title="canEdit ? `Edit ${chip.label}` : `View ${chip.label}`"
              @click="editSection(chip.section)"
            >
              <span class="policy-chip__label">{{ chip.label }}:</span>
              <span class="policy-chip__value">{{ chip.value }}</span>
            </button>
          </div>

          <!-- Main Workspace Tabs: Endpoints First! -->
          <NTabs v-model:value="activeTab" type="line" animated class="ws-tabs">
            <NTabPane name="endpoints" :tab="`Endpoints (${endpoints.length})`">
              <SectionCard>
                <div class="ep-bar">
                  <div class="ep-bar__left">
                    <div v-if="showGrpcTab" class="proto-switch">
                      <button
                        type="button"
                        class="proto-btn"
                        :class="{ 'proto-btn--active': protocol === 'http' }"
                        @click="protocol = 'http'"
                      >
                        HTTP <span class="mono">{{ httpCount }}</span>
                      </button>
                      <button
                        type="button"
                        class="proto-btn"
                        :class="{ 'proto-btn--active': protocol === 'grpc' }"
                        @click="protocol = 'grpc'"
                      >
                        gRPC <span class="mono">{{ grpcCount }}</span>
                      </button>
                    </div>
                  </div>
                  <div class="ep-toolbar-actions">
                    <NButton
                      v-if="app.backend.swagger_url"
                      size="small"
                      secondary
                      @click="showSwagger = true"
                    >
                      Swagger
                    </NButton>
                    <NButton
                      v-if="hasWildcardEndpoint || app.allow_wildcard"
                      size="small"
                      secondary
                      @click="showSeenPaths = true"
                    >
                      Seen paths
                    </NButton>
                    <NButton
                      v-if="canEdit && hasGrpc"
                      size="small"
                      secondary
                      @click="showGrpcReflection = true"
                    >
                      gRPC reflection
                    </NButton>
                    <NButton v-if="canEdit" size="small" secondary @click="showImport = true">
                      <template #icon><NIcon :component="ClipboardOutline" /></template>
                      Import
                    </NButton>
                    <NButton v-if="canEdit" size="small" type="primary" @click="openCreate">
                      <template #icon><NIcon :component="AddOutline" /></template>
                      Endpoint
                    </NButton>
                  </div>
                </div>

                <!-- Streamlined Filters -->
                <div class="ep-filters">
                  <NCheckbox
                    v-if="canEdit && filteredEndpoints.length"
                    :checked="allFilteredSelected"
                    :indeterminate="someFilteredSelected"
                    title="Select all visible endpoints"
                    @update:checked="toggleSelectAllFiltered"
                  />
                  <NInput
                    v-model:value="filters.search"
                    size="small"
                    placeholder="Search path, method, ID, rewrite…"
                    clearable
                    class="ep-filters__search"
                  >
                    <template #prefix><NIcon :component="SearchOutline" /></template>
                  </NInput>
                  <NSelect
                    v-if="protocol === 'http'"
                    v-model:value="filters.method"
                    size="small"
                    clearable
                    placeholder="Method"
                    :options="HTTP_METHOD_OPTIONS"
                    class="ep-filters__select"
                  />
                  <NSelect
                    v-model:value="filters.auth"
                    size="small"
                    :options="authOptions"
                    class="ep-filters__select"
                  />
                  <NSelect
                    v-model:value="filters.status"
                    size="small"
                    :options="statusOptions"
                    class="ep-filters__select"
                  />
                  <NPopover v-if="protocol === 'http'" trigger="click" placement="bottom-end">
                    <template #trigger>
                      <NButton
                        size="small"
                        :secondary="activeExtraFiltersCount > 0"
                        :quaternary="activeExtraFiltersCount === 0"
                        :type="activeExtraFiltersCount > 0 ? 'primary' : 'default'"
                      >
                        <template #icon><NIcon :component="FilterOutline" /></template>
                        More{{ activeExtraFiltersCount ? ` (${activeExtraFiltersCount})` : "" }}
                      </NButton>
                    </template>
                    <div class="more-filters">
                      <span class="field-label">Trailing slash</span>
                      <NSelect
                        v-model:value="filters.slash"
                        size="small"
                        :options="slashOptions"
                        style="width: 190px"
                      />
                    </div>
                  </NPopover>
                </div>

                <!-- Bulk Action Bar -->
                <div v-if="canEdit && selectedIds.size > 0" class="bulk-bar">
                  <span class="bulk-bar__count">
                    <strong>{{ selectedIds.size }}</strong> selected
                  </span>
                  <div class="bulk-bar__actions">
                    <NButton size="tiny" secondary :loading="bulkBusy" @click="bulkSetActive(true)">
                      <template #icon><NIcon :component="PlayOutline" /></template>
                      Activate
                    </NButton>
                    <NButton size="tiny" secondary :loading="bulkBusy" @click="bulkSetActive(false)">
                      <template #icon><NIcon :component="PauseOutline" /></template>
                      Deactivate
                    </NButton>
                    <NButton
                      size="tiny"
                      type="error"
                      secondary
                      :loading="bulkBusy"
                      @click="bulkDelete"
                    >
                      <template #icon><NIcon :component="TrashOutline" /></template>
                      Delete
                    </NButton>
                    <NButton size="tiny" quaternary :disabled="bulkBusy" @click="clearSelection">
                      Clear
                    </NButton>
                  </div>
                </div>

                <!-- Endpoint Rows -->
                <NSpin :show="loadingEndpoints">
                  <div v-if="filteredEndpoints.length" class="ep-list">
                    <div
                      v-for="endpoint in filteredEndpoints"
                      :key="endpoint.id"
                      class="ep-row"
                      :class="{
                        'ep-row--inactive': !endpoint.active,
                        'ep-row--selected': selectedIds.has(endpoint.id)
                      }"
                      role="button"
                      tabindex="0"
                      @click="openDetail(endpoint)"
                      @keydown.enter="openDetail(endpoint)"
                    >
                      <span v-if="canEdit" class="ep-row__check" @click.stop>
                        <NCheckbox
                          :checked="selectedIds.has(endpoint.id)"
                          @update:checked="toggleSelectEndpoint(endpoint.id)"
                        />
                      </span>

                      <div class="ep-row__head">
                        <MethodBadge :method="endpoint.http.method" :grpc="endpoint.type === 'grpc'" />
                        <div class="ep-row__path-wrap">
                          <div class="ep-row__path-line">
                            <code class="ep-row__path">
                              {{ endpoint.type === "grpc" ? endpoint.grpc.path : endpoint.http.path }}
                            </code>
                            <span
                              v-if="allowsTrailingSlash(endpoint)"
                              class="ep-row__slash mono"
                              :title="`Trailing slash allowed: ${endpoint.http.path}/ also reaches this endpoint`"
                            >
                              /
                            </span>
                          </div>
                          <div
                            v-if="endpointPolicyBadges(endpoint).length"
                            class="ep-row__badges"
                          >
                            <span
                              v-for="(badge, idx) in endpointPolicyBadges(endpoint)"
                              :key="idx"
                              class="ep-pill"
                              :class="badge.tone ? `ep-pill--${badge.tone}` : ''"
                            >
                              {{ badge.text }}
                            </span>
                          </div>
                        </div>
                      </div>

                      <div v-if="appMetricsAvailable" class="ep-row__spark" title="RPS, last hour">
                        <template v-if="endpointsRps[endpoint.id]?.length">
                          <div class="ep-row__spark-chart">
                            <SparklineChart
                              :points="endpointsRps[endpoint.id] ?? []"
                              color="var(--c-primary)"
                              :height="22"
                              :format-value="formatRowRps"
                            />
                          </div>
                          <span class="ep-row__rps mono">
                            {{ formatRowRps(endpointRps(endpoint.id) ?? 0) }}
                          </span>
                        </template>
                        <span v-else class="ep-row__rps ep-row__rps--empty mono">—</span>
                      </div>

                      <div class="ep-row__foot">
                        <span class="ep-row__flags">
                          <NIcon
                            class="ep-row__lock"
                            :class="{ 'ep-row__lock--open': !endpoint.auth.enabled }"
                            :component="endpoint.auth.enabled ? LockClosedOutline : LockOpenOutline"
                            :title="endpoint.auth.enabled ? 'Auth enabled' : 'Public endpoint'"
                          />
                          <span v-if="!endpoint.active" class="ep-row__off">off</span>
                        </span>
                        <span v-if="canEdit" class="ep-row__actions" @click.stop>
                          <NButton
                            v-if="endpoint.type === 'http'"
                            quaternary
                            circle
                            size="small"
                            title="Test request"
                            @click="openTest(endpoint)"
                          >
                            <NIcon :component="FlashOutline" />
                          </NButton>
                          <NButton
                            quaternary
                            circle
                            size="small"
                            title="Edit endpoint"
                            @click="openEdit(endpoint)"
                          >
                            <NIcon :component="CreateOutline" />
                          </NButton>
                          <NButton
                            class="danger-icon-button"
                            quaternary
                            circle
                            size="small"
                            type="error"
                            title="Delete endpoint"
                            @click="confirmDeleteEndpoint(endpoint)"
                          >
                            <NIcon :component="TrashOutline" />
                          </NButton>
                        </span>
                      </div>
                    </div>
                  </div>
                  <EmptyState
                    v-else
                    size="small"
                    :description="
                      endpoints.length
                        ? 'No endpoints match the current filters.'
                        : 'No endpoints registered yet.'
                    "
                  >
                    <NButton v-if="canEdit && !endpoints.length" type="primary" @click="openCreate">
                      Create the first endpoint
                    </NButton>
                  </EmptyState>
                </NSpin>
              </SectionCard>
            </NTabPane>

            <NTabPane name="config" tab="Configuration">
              <div class="config-grid">
                <SectionCard title="Backend">
                  <template #extra>
                    <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'backend-extra')">
                      Edit
                    </NButton>
                  </template>
                  <div class="kv-list">
                    <div class="kv-list__row">
                      <span class="kv-list__label">URL</span>
                      <CopyText :value="app.backend.url" label="Backend URL" />
                    </div>
                    <div v-if="app.backend.swagger_url" class="kv-list__row">
                      <span class="kv-list__label">Swagger</span>
                      <CopyText :value="app.backend.swagger_url" label="Swagger URL" />
                    </div>
                    <div v-if="app.backend.grpc_url" class="kv-list__row">
                      <span class="kv-list__label">gRPC</span>
                      <CopyText :value="app.backend.grpc_url" label="gRPC URL" />
                    </div>
                  </div>
                  <div
                    v-if="Object.keys(app.backend.headers).length || Object.keys(app.backend.query_params).length"
                    class="backend-extras"
                  >
                    <div v-if="Object.keys(app.backend.headers).length">
                      <span class="muted backend-extras__label">Headers</span>
                      <KeyValueGrid :items="toItems(app.backend.headers)" />
                    </div>
                    <div v-if="Object.keys(app.backend.query_params).length">
                      <span class="muted backend-extras__label">Query params</span>
                      <KeyValueGrid :items="toItems(app.backend.query_params)" />
                    </div>
                  </div>
                </SectionCard>

                <SectionCard title="Authentication">
                  <template #extra>
                    <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'auth')">
                      Edit
                    </NButton>
                  </template>
                  <AuthSummary :auth="app.auth" />
                </SectionCard>

                <SectionCard title="Logging">
                  <template #extra>
                    <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'logging')">
                      Edit
                    </NButton>
                  </template>
                  <LoggingSummary :logging="app.logging" />
                </SectionCard>

                <SectionCard title="Compression">
                  <template #extra>
                    <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'compression')">
                      Edit
                    </NButton>
                  </template>
                  <CompressionSummary :compression="app.compression" />
                </SectionCard>

                <SectionCard title="Rate limit">
                  <template #extra>
                    <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'rate-limit')">
                      Edit
                    </NButton>
                  </template>
                  <RateLimitSummary :rate-limit="app.rate_limit" />
                </SectionCard>

                <SectionCard title="Variables">
                  <template #extra>
                    <div class="vars-extra">
                      <SwitchField v-model="showInterpolatedVars" label="Resolved" />
                      <NButton v-if="canEdit" size="tiny" quaternary @click="appForm.open(app, 'variables')">
                        Edit
                      </NButton>
                    </div>
                  </template>
                  <KeyValueGrid :items="previewVariables" empty-text="No variables" />
                </SectionCard>
              </div>
            </NTabPane>

            <NTabPane v-if="appMetricsAvailable" name="traffic" tab="Traffic">
              <SectionCard title="Application traffic">
                <TrafficPanel kind="app" :id="app.id" />
              </SectionCard>
            </NTabPane>
          </NTabs>
        </div>

        <EmptyState v-else-if="!loadingApp" description="Application not found.">
          <NButton @click="router.push({ name: 'apps' })">Back to applications</NButton>
        </EmptyState>
      </NSpin>
    </template>

    <!-- Drawers & panels -->
    <EndpointFormDrawer
      v-model:show="showForm"
      :endpoint="editingEndpoint"
      :app="app"
      :prefill="formPrefill"
      @saved="loadEndpoints"
    />
    <EndpointDetailDrawer
      v-model:show="showDetail"
      :endpoint-id="detailId"
      :app="app"
      @edit="onDetailEdit"
      @test="openTest"
      @grpc="showGrpcInstruction = true"
      @changed="loadEndpoints"
    />
    <EndpointTestPanel v-model:show="showTest" :endpoint="testEndpoint" :app="app" />
    <SwaggerSyncPanel
      v-if="app"
      v-model:show="showSwagger"
      :app="app"
      :endpoints="endpoints"
      :readonly="!canEdit"
      @changed="loadEndpoints"
    />
    <SeenPathsPanel
      v-if="app"
      v-model:show="showSeenPaths"
      :app="app"
      :endpoints="endpoints"
      :readonly="!canEdit"
      @create="openCreateFromSeenPath"
    />
    <GrpcReflectionPanel
      v-if="app"
      v-model:show="showGrpcReflection"
      :app="app"
      :endpoints="endpoints"
      @changed="loadEndpoints"
    />
    <GrpcInstructionPanel v-if="app" v-model:show="showGrpcInstruction" :app="app" />
    <EndpointImportPanel
      v-if="app && canEdit"
      v-model:show="showImport"
      :app="app"
      :endpoints="endpoints"
      @changed="loadEndpoints"
    />
  </PageContainer>
</template>

<style scoped>
.workspace {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.dir-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.dir-head__sub {
  margin: 4px 0 0;
  font-size: 13px;
}

.dir-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
  gap: 12px;
}

.dir-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 15px 16px;
  border-radius: 11px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  transition: border-color 0.14s ease, background-color 0.14s ease, transform 0.12s ease;
}

.dir-card:hover {
  border-color: var(--c-primary-border);
  background: var(--c-surface-2);
  transform: translateY(-1px);
}

.dir-card--inactive {
  opacity: 0.7;
}

.dir-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dir-card__name {
  font-size: 14.5px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dir-card__tags {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.dir-card__route {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.app-head__title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.app-head__title {
  margin: 0;
  font-size: 21px;
  font-weight: 700;
}

.group-tag {
  color: var(--c-text-2);
  background: var(--c-surface-2);
}

.grpc-tag {
  color: var(--c-badge-grpc-fg);
  background: var(--c-badge-grpc-bg);
}

.readonly-tag {
  color: var(--c-text-3);
  background: var(--c-surface-2);
}

.app-head__meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 5px;
  font-size: 12.5px;
  color: var(--c-text-3);
}

.app-head__arrow {
  color: var(--c-text-3);
}

.app-head__id {
  color: var(--c-text-3);
  font-size: 12px;
}

.app-head__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

/* Policy ribbon */
.policy-ribbon {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
  padding: 9px 12px;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
}

.policy-ribbon__title {
  font-size: 10.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--c-text-3);
  margin-right: 4px;
}

.policy-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-text-2);
  font-size: 12px;
  cursor: pointer;
  transition: border-color 0.12s ease, background-color 0.12s ease;
}

.policy-chip:hover {
  border-color: var(--c-border-strong);
  color: var(--c-text);
}

.policy-chip--primary {
  border-color: var(--c-primary-border);
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.policy-chip--warning {
  border-color: var(--c-warning);
  background: var(--c-warning-soft);
  color: var(--c-warning);
}

.policy-chip--muted {
  color: var(--c-text-3);
}

.policy-chip__label {
  opacity: 0.78;
}

.policy-chip__value {
  font-weight: 600;
}

.ws-tabs :deep(.n-tabs-nav) {
  margin-bottom: 12px;
}

/* Endpoints bar */
.ep-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.proto-switch {
  display: inline-flex;
  padding: 2px;
  border-radius: 8px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  gap: 2px;
}

.proto-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--c-text-2);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.proto-btn--active {
  background: var(--c-surface);
  color: var(--c-text);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
}

.ep-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-left: auto;
}

.ep-filters {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.ep-filters__search {
  flex: 1 1 200px;
  max-width: 300px;
}

.ep-filters__select {
  width: 132px;
}

.more-filters {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--c-text-3);
}

.bulk-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 8px 12px;
  margin-bottom: 10px;
  border-radius: 9px;
  border: 1px solid var(--c-primary-border);
  background: var(--c-primary-soft);
  font-size: 12.5px;
}

.bulk-bar__count {
  color: var(--c-text);
}

.bulk-bar__actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.ep-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.ep-row {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  padding: 9px 12px;
  border: 1px solid var(--c-border);
  border-radius: 9px;
  background: var(--c-surface);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.12s ease, background-color 0.12s ease;
}

.ep-row:hover {
  border-color: var(--c-border-strong);
  background: var(--c-surface-2);
}

.ep-row--selected {
  border-color: var(--c-primary-border);
  background: var(--c-primary-soft);
}

.ep-row--inactive {
  opacity: 0.65;
}

.ep-row__check {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
}

.ep-row__head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1 1 auto;
  min-width: 0;
}

.ep-row__path-wrap {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
  flex: 1 1 auto;
}

.ep-row__path-line {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.ep-row__path {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--c-text);
  min-width: 0;
  overflow-wrap: anywhere;
}

.ep-row__slash {
  flex-shrink: 0;
  font-size: 10.5px;
  color: var(--c-teal);
  background: var(--c-surface-2);
  border: 1px solid var(--c-border-strong);
  padding: 0 6px;
  border-radius: 999px;
}

.ep-row__badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}

.ep-pill {
  font-size: 10.5px;
  font-weight: 500;
  padding: 0 6px;
  border-radius: 5px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-text-3);
  line-height: 1.6;
}

.ep-pill--info {
  border-color: var(--c-primary-border);
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.ep-pill--warn {
  border-color: transparent;
  background: var(--c-warning-soft);
  color: var(--c-warning);
}

.ep-row__spark {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  width: 132px;
  flex-shrink: 0;
}

.ep-row__spark-chart {
  width: 86px;
}

.ep-row__rps {
  font-size: 11.5px;
  color: var(--c-text-2);
  min-width: 36px;
  text-align: right;
}

.ep-row__rps--empty {
  color: var(--c-text-3);
}

.ep-row__foot {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.ep-row__flags {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ep-row__lock {
  color: var(--c-text-3);
}

.ep-row__lock--open {
  color: var(--c-warning);
}

.ep-row__off {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--c-warning);
  background: var(--c-warning-soft);
  padding: 1px 6px;
  border-radius: 999px;
}

.ep-row__actions {
  display: flex;
  align-items: center;
  gap: 2px;
}

/* Configuration tab grid */
.config-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.kv-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.kv-list__row {
  display: grid;
  grid-template-columns: 80px 1fr;
  gap: 12px;
  align-items: center;
}

.kv-list__label {
  font-size: 12px;
  color: var(--c-text-3);
}

.backend-extras {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--c-border);
}

.backend-extras__label {
  display: block;
  font-size: 11.5px;
  margin-bottom: 6px;
}

.vars-extra {
  display: flex;
  align-items: center;
  gap: 10px;
}

@media (max-width: 920px) {
  .config-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .ep-row {
    flex-wrap: wrap;
    gap: 8px;
  }

  .ep-row__spark {
    width: auto;
  }
}
</style>
