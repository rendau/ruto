<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { NButton, NIcon, NPopover, NTag, useMessage } from "naive-ui";
import {
  CheckmarkCircleOutline,
  ChevronDownOutline,
  RefreshOutline,
  RocketOutline,
  SyncOutline
} from "@vicons/ionicons5";
import { storeToRefs } from "pinia";
import { useAuthStore } from "@/stores/auth";
import { useSnapshotStore } from "@/stores/snapshot";
import { useConfirm } from "@/composables/useConfirm";
import { apiErrorMessage } from "@/api/http";
import { formatUnixAge } from "@/lib/datetime";
import CopyText from "@/components/common/CopyText.vue";

const router = useRouter();
const message = useMessage();
const authStore = useAuthStore();
const snapshotStore = useSnapshotStore();
const { confirmAction } = useConfirm();

const {
  version,
  deploying,
  hasPendingChanges,
  gateways,
  gatewaysTotal,
  syncedCount,
  behindCount,
  offlineCount
} = storeToRefs(snapshotStore);

const open = ref(false);
const refreshing = ref(false);

const shortVersion = computed(() => (version.value ? version.value.slice(0, 8) : "—"));

const chipTone = computed<"warning" | "error" | "success" | "neutral">(() => {
  if (hasPendingChanges.value) return "warning";
  if (offlineCount.value > 0) return "error";
  if (behindCount.value > 0) return "warning";
  if (gatewaysTotal.value > 0) return "success";
  return "neutral";
});

const statusLabel = computed(() => {
  if (hasPendingChanges.value) return "Unpublished edits";
  if (gatewaysTotal.value === 0) return shortVersion.value;
  if (behindCount.value > 0) return `${syncedCount.value}/${gatewaysTotal.value} synced`;
  return `${gatewaysTotal.value}/${gatewaysTotal.value} synced`;
});

function deploy(): void {
  if (deploying.value) return;
  open.value = false;
  confirmAction({
    title: "Deploy snapshot",
    content: "Push the latest configuration snapshot to all connected gateways?",
    positiveText: "Deploy",
    onConfirm: runDeploy
  });
}

async function runDeploy(): Promise<void> {
  try {
    await snapshotStore.deploy();
    message.success("Deploy started");
  } catch (error) {
    message.error(apiErrorMessage(error, "Unable to start deploy"));
  }
}

async function refresh(): Promise<void> {
  refreshing.value = true;
  try {
    await snapshotStore.refreshStatus();
  } finally {
    refreshing.value = false;
  }
}

function goGateways(): void {
  open.value = false;
  void router.push({ name: "gateways" });
}
</script>

<template>
  <div class="snap-wrap">
    <NPopover
      v-model:show="open"
      trigger="click"
      placement="bottom-end"
      :show-arrow="false"
      style="padding: 14px; width: 320px"
    >
      <template #trigger>
        <button
          type="button"
          class="snap-chip"
          :class="`snap-chip--${chipTone}`"
          title="Snapshot & gateway sync status"
        >
          <span class="snap-chip__dot" :class="{ 'snap-chip__dot--pulse': hasPendingChanges }" />
          <span class="snap-chip__status">{{ statusLabel }}</span>
          <span v-if="!hasPendingChanges && gatewaysTotal > 0" class="snap-chip__ver mono">
            {{ shortVersion }}
          </span>
          <NIcon :component="ChevronDownOutline" :size="12" class="snap-chip__chev" />
        </button>
      </template>

      <div class="snap-pop">
        <div class="snap-pop__head">
          <div>
            <div class="snap-pop__title">Snapshot status</div>
            <CopyText v-if="version" :value="version" :label="shortVersion" class="snap-pop__ver" />
            <span v-else class="muted snap-pop__empty">No snapshot yet</span>
          </div>
          <NButton quaternary circle size="small" :loading="refreshing" title="Refresh" @click="refresh">
            <template #icon><NIcon :component="RefreshOutline" /></template>
          </NButton>
        </div>

        <div v-if="hasPendingChanges" class="snap-pop__banner">
          You saved configuration edits since the last deploy. Deploy to roll them out to gateways.
        </div>

        <div class="snap-pop__section">
          <div class="snap-pop__section-head">
            <span class="section-label">Gateways ({{ gatewaysTotal }})</span>
            <button type="button" class="snap-pop__link" @click="goGateways">Manage →</button>
          </div>
          <div v-if="gateways.length" class="snap-pop__gws">
            <div v-for="gw in gateways" :key="gw.gateway_id" class="snap-gw">
              <div class="snap-gw__main">
                <span class="snap-gw__dot" :class="`snap-gw__dot--${gw.status}`" />
                <span class="snap-gw__id mono">{{ gw.gateway_id }}</span>
              </div>
              <div class="snap-gw__right">
                <NTag
                  size="tiny"
                  :bordered="false"
                  :type="gw.snapshot_version === version ? 'success' : 'warning'"
                >
                  {{ gw.snapshot_version === version ? "synced" : "behind" }}
                </NTag>
                <span class="snap-gw__age muted">{{ formatUnixAge(gw.last_apply_at_unix) }}</span>
              </div>
            </div>
          </div>
          <p v-else class="muted snap-pop__empty">No connected gateways reported.</p>
        </div>

        <div v-if="authStore.canDeploy" class="snap-pop__footer">
          <NButton
            block
            size="small"
            :type="hasPendingChanges ? 'primary' : 'default'"
            :secondary="!hasPendingChanges"
            :loading="deploying"
            @click="deploy"
          >
            <template #icon>
              <NIcon :component="deploying ? SyncOutline : RocketOutline" />
            </template>
            {{ hasPendingChanges ? "Deploy pending changes" : "Deploy snapshot" }}
          </NButton>
        </div>
      </div>
    </NPopover>

    <NButton
      v-if="authStore.canDeploy"
      size="small"
      :type="hasPendingChanges ? 'primary' : 'default'"
      :secondary="!hasPendingChanges"
      :loading="deploying"
      aria-label="Deploy snapshot"
      @click="deploy"
    >
      <template #icon>
        <NIcon
          :component="
            deploying ? SyncOutline : hasPendingChanges ? RocketOutline : CheckmarkCircleOutline
          "
        />
      </template>
      <span class="snap-deploy-label">Deploy</span>
    </NButton>
  </div>
</template>

<style scoped>
.snap-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.snap-chip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-text-2);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease;
}

.snap-chip:hover {
  border-color: var(--c-border-strong);
  background: var(--c-surface-2);
}

.snap-chip--warning {
  border-color: var(--c-warning);
  background: var(--c-warning-soft);
  color: var(--c-warning);
}

.snap-chip--error {
  border-color: var(--c-error);
  background: var(--c-error-soft);
  color: var(--c-error);
}

.snap-chip--success {
  border-color: var(--c-border);
  background: var(--c-surface);
  color: var(--c-text-2);
}

.snap-chip__dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--c-text-3);
  flex-shrink: 0;
}

.snap-chip--success .snap-chip__dot {
  background: var(--c-success);
}

.snap-chip--warning .snap-chip__dot {
  background: var(--c-warning);
}

.snap-chip--error .snap-chip__dot {
  background: var(--c-error);
}

.snap-chip__dot--pulse {
  animation: snap-pulse 1.8s ease-in-out infinite;
}

@keyframes snap-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.35; }
}

.snap-chip__status {
  white-space: nowrap;
}

.snap-chip__ver {
  font-size: 11.5px;
  color: var(--c-text-3);
  padding-left: 6px;
  border-left: 1px solid var(--c-border);
}

.snap-chip__chev {
  color: var(--c-text-3);
}

.snap-pop {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.snap-pop__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.snap-pop__title {
  font-size: 13px;
  font-weight: 600;
  color: var(--c-text);
  margin-bottom: 2px;
}

.snap-pop__ver {
  font-size: 12px;
}

.snap-pop__banner {
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--c-warning-soft);
  color: var(--c-warning);
  font-size: 12px;
  line-height: 1.45;
}

.snap-pop__section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.snap-pop__section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.snap-pop__link {
  padding: 0;
  border: none;
  background: none;
  color: var(--c-primary);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.snap-pop__link:hover {
  text-decoration: underline;
}

.snap-pop__gws {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 180px;
  overflow-y: auto;
}

.snap-gw {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 7px;
  background: var(--c-surface-2);
  font-size: 12px;
}

.snap-gw__main {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.snap-gw__dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  flex-shrink: 0;
}

.snap-gw__dot--online {
  background: var(--c-success);
}

.snap-gw__dot--stale {
  background: var(--c-warning);
}

.snap-gw__dot--offline {
  background: var(--c-error);
}

.snap-gw__id {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.snap-gw__right {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.snap-gw__age {
  font-size: 11px;
}

.snap-pop__empty {
  margin: 0;
  font-size: 12px;
}

.snap-pop__footer {
  padding-top: 8px;
  border-top: 1px solid var(--c-border);
}

@media (max-width: 720px) {
  .snap-chip__ver,
  .snap-deploy-label {
    display: none;
  }
}
</style>
