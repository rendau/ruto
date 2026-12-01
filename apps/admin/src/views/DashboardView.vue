<script setup lang="ts">
import { computed, h, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  NButton,
  NDataTable,
  NIcon,
  NSpin,
  NTag,
  useMessage,
  type DataTableColumns
} from "naive-ui";
import {
  AppsOutline,
  GitPullRequestOutline,
  OptionsOutline,
  RefreshOutline,
  ServerOutline,
  ShieldCheckmarkOutline
} from "@vicons/ionicons5";
import { getStats } from "@/api/stats";
import { listGateways } from "@/api/gateway";
import { listChangeRequests } from "@/api/changeRequest";
import { getClientStatOverview } from "@/api/clientStat";
import { apiErrorMessage } from "@/api/http";
import { useAuthStore } from "@/stores/auth";
import { useSnapshotStore } from "@/stores/snapshot";
import { useChangeRequestsStore } from "@/stores/changeRequests";
import { formatDuration, formatUnixAge } from "@/lib/datetime";
import { formatBytes, formatCompact } from "@/lib/format";
import { useIsMobile } from "@/composables/useIsMobile";
import PageContainer from "@/components/common/PageContainer.vue";
import SectionCard from "@/components/common/SectionCard.vue";
import GatewayCard from "@/components/gateway/GatewayCard.vue";
import GatewayDetailDrawer from "@/components/gateway/GatewayDetailDrawer.vue";
import ChangeRequestDetailDrawer from "@/components/changerequest/ChangeRequestDetailDrawer.vue";
import type {
  ChangeRequestMain,
  ClientStatOverviewRep,
  GatewayStateItem,
  StatsResponse
} from "@/api/types";

const router = useRouter();
const message = useMessage();
const authStore = useAuthStore();
const snapshotStore = useSnapshotStore();
const changeRequestsStore = useChangeRequestsStore();
const isMobile = useIsMobile();

const stats = ref<StatsResponse | null>(null);
const gateways = ref<GatewayStateItem[]>([]);
const security24h = ref<ClientStatOverviewRep | null>(null);
const pendingCRs = ref<ChangeRequestMain[]>([]);
const loading = ref(false);

const selectedGateway = ref<GatewayStateItem | null>(null);
const showGatewayDetail = ref(false);

const selectedCrId = ref<number | null>(null);
const showCrDetail = ref(false);

const syncedGateways = computed(() =>
  gateways.value.filter((g) => g.snapshot_version === snapshotStore.version).length
);
const onlineGateways = computed(() => gateways.value.filter((g) => g.status === "online").length);
const behindGateways = computed(() => gateways.value.length - syncedGateways.value);

const topMethods = computed(() => {
  const methods = [...(stats.value?.methods ?? [])].sort((a, b) => b.total - a.total).slice(0, 8);
  const max = Math.max(1, ...methods.map((m) => m.total));
  return methods.map((m) => ({ ...m, pct: Math.round((m.total / max) * 100) }));
});

const uptime = computed(() => formatDuration(stats.value?.core_uptime_seconds ?? 0));

const gatewayColumns: DataTableColumns<GatewayStateItem> = [
  {
    title: "Gateway",
    key: "gateway_id",
    render: (row) =>
      h("div", { class: "gw-cell" }, [
        h("span", { class: "gw-cell__id mono" }, row.gateway_id || "—"),
        h("span", { class: "gw-cell__host muted" }, row.host_name || "")
      ])
  },
  {
    title: "Status",
    key: "status",
    width: 110,
    render: (row) =>
      h(
        NTag,
        {
          size: "small",
          bordered: false,
          type:
            row.status === "online" ? "success" : row.status === "stale" ? "warning" : "error"
        },
        { default: () => row.status }
      )
  },
  {
    title: "Snapshot",
    key: "snapshot_version",
    width: 110,
    render: (row) =>
      h(
        NTag,
        {
          size: "small",
          bordered: false,
          type: row.snapshot_version === snapshotStore.version ? "success" : "warning"
        },
        { default: () => (row.snapshot_version === snapshotStore.version ? "synced" : "behind") }
      )
  },
  {
    title: "Applied age",
    key: "last_apply_at_unix",
    width: 120,
    render: (row) => formatUnixAge(row.last_apply_at_unix)
  },
  {
    title: "Resources",
    key: "resources",
    width: 150,
    render: (row) =>
      h("span", { class: "muted mono" }, `${formatBytes(row.memory_alloc_bytes)} · ${row.goroutines_count} gr`)
  }
];

function openGateway(gw: GatewayStateItem): void {
  selectedGateway.value = gw;
  showGatewayDetail.value = true;
}

function gatewayRowProps(row: GatewayStateItem) {
  return {
    style: "cursor: pointer",
    onClick: () => openGateway(row)
  };
}

function openCr(id: number): void {
  selectedCrId.value = id;
  showCrDetail.value = true;
}

async function load(): Promise<void> {
  loading.value = true;
  try {
    const [statsRep, gatewaysRep, secRep, crRep] = await Promise.all([
      getStats(),
      listGateways().catch(() => ({ results: [] })),
      getClientStatOverview(86400).catch(() => null),
      authStore.isAdmin
        ? listChangeRequests({ page: 0, page_size: 5, status: "pending" }).catch(() => ({
            results: []
          }))
        : Promise.resolve({ results: [] })
    ]);
    stats.value = statsRep;
    gateways.value = gatewaysRep.results ?? [];
    security24h.value = secRep;
    pendingCRs.value = crRep.results ?? [];
    void snapshotStore.refreshStatus();
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to load dashboard"));
  } finally {
    loading.value = false;
  }
}

function onCrChanged(): void {
  void changeRequestsStore.loadPendingCount();
  void load();
}

onMounted(load);
</script>

<template>
  <PageContainer :width="1240">
    <div class="page-head">
      <div>
        <h1 class="page-head__title">Dashboard</h1>
        <p class="page-head__sub muted">Control plane overview · core uptime {{ uptime }}</p>
      </div>
      <NButton secondary :loading="loading" @click="load">
        <template #icon><NIcon :component="RefreshOutline" /></template>
        Refresh
      </NButton>
    </div>

    <!-- Pending MCP Change Requests Callout -->
    <div v-if="authStore.isAdmin && pendingCRs.length" class="cr-banner">
      <div class="cr-banner__left">
        <NTag size="small" type="warning" :bordered="false">
          <template #icon><NIcon :component="GitPullRequestOutline" /></template>
          {{ pendingCRs.length }} pending
        </NTag>
        <span class="cr-banner__text">
          AI agent change request{{ pendingCRs.length === 1 ? "" : "s" }} awaiting review
          <span class="muted">· #{{ pendingCRs[0]?.id }} {{ pendingCRs[0]?.title }}</span>
        </span>
      </div>
      <div class="cr-banner__actions">
        <NButton size="small" type="warning" secondary @click="openCr(pendingCRs[0]!.id)">
          Review #{{ pendingCRs[0]?.id }}
        </NButton>
        <NButton size="small" quaternary @click="router.push({ name: 'change-requests' })">
          All requests →
        </NButton>
      </div>
    </div>

    <NSpin :show="loading">
      <div class="dash-body">
        <!-- 4 Actionable KPI Cards -->
        <div class="kpi-grid">
          <button type="button" class="kpi" @click="router.push({ name: 'gateways' })">
            <div class="kpi__top">
              <span class="kpi__label">Gateways sync</span>
              <NIcon :component="ServerOutline" :size="17" class="kpi__icon" />
            </div>
            <div class="kpi__value-row">
              <span class="kpi__value tabular">
                {{ gateways.length ? `${syncedGateways}/${gateways.length}` : "0" }}
              </span>
              <NTag
                v-if="gateways.length"
                size="tiny"
                :bordered="false"
                :type="behindGateways > 0 ? 'warning' : 'success'"
              >
                {{ behindGateways > 0 ? `${behindGateways} behind` : "all synced" }}
              </NTag>
            </div>
            <div class="kpi__sub muted">
              {{ onlineGateways }} online · target {{ snapshotStore.version.slice(0, 8) || "—" }}
            </div>
          </button>

          <button type="button" class="kpi" @click="router.push({ name: 'apps' })">
            <div class="kpi__top">
              <span class="kpi__label">Routing surface</span>
              <NIcon :component="AppsOutline" :size="17" class="kpi__icon" />
            </div>
            <div class="kpi__value-row">
              <span class="kpi__value tabular">{{ stats?.endpoints_total ?? 0 }}</span>
              <span class="kpi__unit muted">endpoints</span>
            </div>
            <div class="kpi__sub muted">
              {{ stats?.apps_active ?? 0 }}/{{ stats?.apps_total ?? 0 }} active apps ·
              {{ stats?.endpoints_active ?? 0 }} active endpoints
            </div>
          </button>

          <button type="button" class="kpi" @click="router.push({ name: 'security' })">
            <div class="kpi__top">
              <span class="kpi__label">Security (24h)</span>
              <NIcon :component="ShieldCheckmarkOutline" :size="17" class="kpi__icon" />
            </div>
            <div class="kpi__value-row">
              <span class="kpi__value tabular">
                {{ security24h ? formatCompact(security24h.totals.requests) : "—" }}
              </span>
              <span class="kpi__unit muted">req</span>
            </div>
            <div class="kpi__sub muted">
              <span :class="{ 'kpi__err': (security24h?.totals.blocked ?? 0) > 0 }">
                {{ security24h ? formatCompact(security24h.totals.blocked) : "0" }} blocked
              </span>
              ·
              <span :class="{ 'kpi__warn': (security24h?.totals.limited ?? 0) > 0 }">
                {{ security24h ? formatCompact(security24h.totals.limited) : "0" }} rate-limited
              </span>
            </div>
          </button>

          <button type="button" class="kpi" @click="router.push({ name: 'root-config' })">
            <div class="kpi__top">
              <span class="kpi__label">Root defaults</span>
              <NIcon :component="OptionsOutline" :size="17" class="kpi__icon" />
            </div>
            <div class="kpi__flags">
              <NTag
                size="small"
                :bordered="false"
                :type="stats?.root_auth_enabled ? 'success' : 'default'"
              >
                Auth: {{ stats?.root_auth_enabled ? "On" : "Off" }}
              </NTag>
              <NTag
                size="small"
                :bordered="false"
                :type="stats?.root_cors_enabled ? 'success' : 'default'"
              >
                CORS: {{ stats?.root_cors_enabled ? "On" : "Off" }}
              </NTag>
            </div>
            <div class="kpi__sub muted">
              {{ stats?.root_jwt_providers ?? 0 }} JWT provider(s) · {{ stats?.users_total ?? 0 }} users
            </div>
          </button>
        </div>

        <div class="dash-grid">
          <SectionCard title="Gateways" :description="`${gateways.length} connected · click a row for details`">
            <template #extra>
              <NButton size="small" secondary @click="router.push({ name: 'gateways' })">
                Manage gateways
              </NButton>
            </template>
            <div v-if="gateways.length && isMobile" class="dash-gw-cards">
              <button
                v-for="gw in gateways"
                :key="gw.gateway_id"
                type="button"
                class="dash-gw-btn"
                @click="openGateway(gw)"
              >
                <GatewayCard
                  :gateway="gw"
                  :current="gw.snapshot_version === snapshotStore.version"
                  behind-text="behind"
                  behind-type="warning"
                />
              </button>
            </div>
            <NDataTable
              v-else-if="gateways.length"
              :columns="gatewayColumns"
              :data="gateways"
              :row-props="gatewayRowProps"
              :bordered="false"
              size="small"
              :scroll-x="680"
            />
            <p v-else class="muted">No gateways are currently connected.</p>
          </SectionCard>

          <SectionCard title="Request methods" description="Endpoints grouped by HTTP method">
            <div v-if="topMethods.length" class="methods">
              <div v-for="m in topMethods" :key="m.method" class="method-row">
                <span class="method-row__name mono">{{ m.method || "—" }}</span>
                <div class="method-row__track">
                  <div class="method-row__fill" :style="{ width: `${m.pct}%` }" />
                </div>
                <span class="method-row__count tabular">
                  <strong>{{ m.active }}</strong
                  ><span class="muted">/{{ m.total }}</span>
                </span>
              </div>
            </div>
            <p v-else class="muted">No endpoints registered yet.</p>
          </SectionCard>
        </div>
      </div>
    </NSpin>

    <GatewayDetailDrawer v-model:show="showGatewayDetail" :gateway="selectedGateway" />
    <ChangeRequestDetailDrawer
      v-model:show="showCrDetail"
      :request-id="selectedCrId"
      @changed="onCrChanged"
    />
  </PageContainer>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.page-head__title {
  margin: 0;
  font-size: 21px;
  font-weight: 700;
}

.page-head__sub {
  margin: 3px 0 0;
  font-size: 13px;
}

.cr-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 10px 14px;
  border-radius: 11px;
  border: 1px solid var(--c-warning);
  background: var(--c-warning-soft);
}

.cr-banner__left {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 13px;
  color: var(--c-text);
}

.cr-banner__text {
  font-weight: 500;
}

.cr-banner__actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dash-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.kpi {
  display: flex;
  flex-direction: column;
  text-align: left;
  padding: 15px 16px;
  border: 1px solid var(--c-border);
  border-radius: 12px;
  background: var(--c-surface);
  color: var(--c-text);
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, transform 0.12s ease;
}

.kpi:hover {
  border-color: var(--c-primary-border);
  background: var(--c-surface-2);
  transform: translateY(-1px);
}

.kpi__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.kpi__label {
  font-size: 12px;
  font-weight: 600;
  color: var(--c-text-2);
}

.kpi__icon {
  color: var(--c-text-3);
}

.kpi__value-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-top: 8px;
}

.kpi__value {
  font-size: 27px;
  font-weight: 700;
  line-height: 1.1;
}

.kpi__unit {
  font-size: 12.5px;
}

.kpi__flags {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 10px;
}

.kpi__sub {
  margin-top: 7px;
  font-size: 12px;
}

.kpi__err {
  color: var(--c-error);
  font-weight: 600;
}

.kpi__warn {
  color: var(--c-warning);
  font-weight: 600;
}

.dash-grid {
  display: grid;
  grid-template-columns: 1.55fr 1fr;
  gap: 14px;
}

.methods {
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.method-row {
  display: grid;
  grid-template-columns: 64px 1fr 64px;
  gap: 12px;
  align-items: center;
}

.method-row__name {
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-2);
}

.method-row__track {
  height: 8px;
  border-radius: 999px;
  background: var(--c-hover-strong);
  overflow: hidden;
}

.method-row__fill {
  height: 100%;
  border-radius: 999px;
  background: var(--c-primary);
  transition: width 0.35s ease;
}

.method-row__count {
  text-align: right;
  font-size: 13px;
}

.dash-gw-cards {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.dash-gw-btn {
  display: block;
  width: 100%;
  padding: 0;
  border: none;
  background: none;
  text-align: left;
  cursor: pointer;
}

:deep(.gw-cell) {
  display: flex;
  flex-direction: column;
}

:deep(.gw-cell__id) {
  font-size: 13px;
}

:deep(.gw-cell__host) {
  font-size: 11.5px;
}

@media (max-width: 1040px) {
  .kpi-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .dash-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }
}
</style>
