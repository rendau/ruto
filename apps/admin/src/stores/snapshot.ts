import { defineStore } from "pinia";
import { computed, ref } from "vue";
import { deploySnapshot, getSnapshotVersion } from "@/api/snapshot";
import { listGateways } from "@/api/gateway";
import type { GatewayStateItem } from "@/api/types";

const PENDING_STORAGE_KEY = "ruto_admin_pending_deploy";
const POLL_INTERVAL_MS = 20_000;

export const useSnapshotStore = defineStore("snapshot", () => {
  const version = ref("");
  const deploying = ref(false);
  const hasPendingChanges = ref(sessionStorage.getItem(PENDING_STORAGE_KEY) === "1");
  const gateways = ref<GatewayStateItem[]>([]);
  const gatewaysLoaded = ref(false);
  let timer: ReturnType<typeof setInterval> | undefined;

  const gatewaysTotal = computed(() => gateways.value.length);
  const onlineCount = computed(
    () => gateways.value.filter((gw) => gw.status === "online").length
  );
  const offlineCount = computed(
    () => gateways.value.filter((gw) => gw.status === "offline").length
  );
  const syncedCount = computed(() =>
    version.value
      ? gateways.value.filter((gw) => gw.snapshot_version === version.value).length
      : 0
  );
  const behindCount = computed(() =>
    version.value
      ? gateways.value.filter((gw) => gw.snapshot_version !== version.value).length
      : 0
  );

  function markPendingChanges(): void {
    hasPendingChanges.value = true;
    sessionStorage.setItem(PENDING_STORAGE_KEY, "1");
  }

  function clearPendingChanges(): void {
    hasPendingChanges.value = false;
    sessionStorage.removeItem(PENDING_STORAGE_KEY);
  }

  async function loadVersion(): Promise<void> {
    try {
      const rep = await getSnapshotVersion();
      version.value = rep.version || "";
    } catch {
      version.value = "";
    }
  }

  async function loadGateways(): Promise<void> {
    try {
      const rep = await listGateways();
      gateways.value = rep.results ?? [];
      gatewaysLoaded.value = true;
    } catch {
      // Keep last known gateway status on transient polling failures.
    }
  }

  async function refreshStatus(): Promise<void> {
    await Promise.all([loadVersion(), loadGateways()]);
  }

  async function deploy(): Promise<void> {
    deploying.value = true;
    try {
      await deploySnapshot();
      clearPendingChanges();
      await refreshStatus();
    } finally {
      deploying.value = false;
    }
  }

  function startPolling(): void {
    if (timer) return;
    void refreshStatus();
    timer = setInterval(() => {
      if (document.hidden) return;
      void refreshStatus();
    }, POLL_INTERVAL_MS);
  }

  function stopPolling(): void {
    clearInterval(timer);
    timer = undefined;
  }

  function reset(): void {
    stopPolling();
    version.value = "";
    gateways.value = [];
    gatewaysLoaded.value = false;
    clearPendingChanges();
  }

  return {
    version,
    deploying,
    hasPendingChanges,
    gateways,
    gatewaysLoaded,
    gatewaysTotal,
    onlineCount,
    offlineCount,
    syncedCount,
    behindCount,
    markPendingChanges,
    clearPendingChanges,
    loadVersion,
    loadGateways,
    refreshStatus,
    deploy,
    startPolling,
    stopPolling,
    reset
  };
});
