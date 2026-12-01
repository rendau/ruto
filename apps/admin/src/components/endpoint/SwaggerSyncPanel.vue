<script setup lang="ts">
import { computed, ref, watch } from "vue";
import {
  NAlert,
  NButton,
  NCheckbox,
  NCollapse,
  NCollapseItem,
  NEmpty,
  NIcon,
  NInput,
  NModal,
  NPopconfirm,
  NSpin,
  useMessage
} from "naive-ui";
import { SearchOutline, TrashOutline } from "@vicons/ionicons5";
import { getAppSwaggerEndpointsDiff } from "@/api/app";
import { createEndpoint, deleteEndpoint } from "@/api/endpoint";
import { apiErrorMessage } from "@/api/http";
import { emptyEndpoint } from "@/lib/entities";
import { useSnapshotStore } from "@/stores/snapshot";
import MethodBadge from "@/components/common/MethodBadge.vue";
import type { AppMain, AppSwaggerEndpoint, EndpointMain } from "@/api/types";

const props = defineProps<{
  show: boolean;
  app: AppMain;
  endpoints: EndpointMain[];
  readonly?: boolean;
}>();
const emit = defineEmits<{ "update:show": [value: boolean]; changed: [] }>();

const message = useMessage();
const snapshotStore = useSnapshotStore();

const loading = ref(false);
const error = ref("");
const search = ref("");
const unregistered = ref<AppSwaggerEndpoint[]>([]);
const registeredInvalid = ref<AppSwaggerEndpoint[]>([]);
const selected = ref<Set<string>>(new Set());
const adding = ref(false);
const deletingKey = ref("");

function keyOf(endpoint: AppSwaggerEndpoint): string {
  return `${endpoint.method} ${endpoint.path}`;
}

function normalizedKeyOf(method: string, path: string): string {
  const p = path.trim().replace(/^\/+|\/+$/g, "");
  return `${method.trim().toUpperCase()} /${p}`;
}

function findRegisteredEndpoint(endpoint: AppSwaggerEndpoint): EndpointMain | undefined {
  const key = keyOf(endpoint);
  return props.endpoints.find(
    (item) => item.type === "http" && normalizedKeyOf(item.http.method, item.http.path) === key
  );
}

const filteredUnregistered = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return unregistered.value;
  return unregistered.value.filter((ep) => `${ep.method} ${ep.path}`.toLowerCase().includes(q));
});

const allVisibleSelected = computed(
  () =>
    filteredUnregistered.value.length > 0 &&
    filteredUnregistered.value.every((ep) => selected.value.has(keyOf(ep)))
);

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  search.value = "";
  selected.value = new Set();
  try {
    const rep = await getAppSwaggerEndpointsDiff(props.app.id);
    unregistered.value = rep.unregistered ?? [];
    registeredInvalid.value = rep.registered_invalid ?? [];
  } catch (err) {
    error.value = apiErrorMessage(err, "Failed to fetch swagger endpoints");
  } finally {
    loading.value = false;
  }
}

function toggle(endpoint: AppSwaggerEndpoint): void {
  if (props.readonly) return;
  const key = keyOf(endpoint);
  const next = new Set(selected.value);
  if (next.has(key)) {
    next.delete(key);
  } else {
    next.add(key);
  }
  selected.value = next;
}

function toggleSelectAllVisible(): void {
  if (props.readonly) return;
  const next = new Set(selected.value);
  if (allVisibleSelected.value) {
    for (const ep of filteredUnregistered.value) {
      next.delete(keyOf(ep));
    }
  } else {
    for (const ep of filteredUnregistered.value) {
      next.add(keyOf(ep));
    }
  }
  selected.value = next;
}

async function addSelected(): Promise<void> {
  const chosen = unregistered.value.filter((endpoint) => selected.value.has(keyOf(endpoint)));
  if (chosen.length === 0) return;
  adding.value = true;
  let created = 0;
  try {
    for (const endpoint of chosen) {
      const draft = emptyEndpoint(props.app.id);
      draft.type = "http";
      draft.http = { method: endpoint.method, path: endpoint.path };
      await createEndpoint(draft);
      created += 1;
    }
    snapshotStore.markPendingChanges();
    message.success(`Added ${created} endpoint(s)`);
    emit("changed");
    emit("update:show", false);
  } catch (err) {
    if (created > 0) snapshotStore.markPendingChanges();
    message.error(apiErrorMessage(err, `Added ${created} endpoint(s), then failed`));
    emit("changed");
  } finally {
    adding.value = false;
  }
}

async function removeRegisteredInvalid(endpoint: AppSwaggerEndpoint): Promise<void> {
  const registered = findRegisteredEndpoint(endpoint);
  if (!registered) {
    message.error("Endpoint not found, refresh the list");
    return;
  }
  deletingKey.value = keyOf(endpoint);
  try {
    await deleteEndpoint(registered.id);
    snapshotStore.markPendingChanges();
    registeredInvalid.value = registeredInvalid.value.filter(
      (item) => keyOf(item) !== keyOf(endpoint)
    );
    message.success("Endpoint deleted");
    emit("changed");
  } catch (err) {
    message.error(apiErrorMessage(err, "Failed to delete endpoint"));
  } finally {
    deletingKey.value = "";
  }
}

watch(
  () => props.show,
  (show) => {
    if (show) void load();
  }
);
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    title="Swagger sync"
    class="swagger-modal"
    :bordered="false"
    @update:show="(value: boolean) => emit('update:show', value)"
  >
    <NSpin :show="loading">
      <NAlert v-if="error" type="error" :bordered="false" class="swagger__alert">{{ error }}</NAlert>

      <div class="swagger">
        <section class="swagger__section">
          <div class="swagger__head">
            <div>
              <span class="section-label">Unregistered ({{ unregistered.length }})</span>
              <p class="muted swagger__sub">In swagger spec, not yet registered in ruto</p>
            </div>
            <NButton
              v-if="!readonly && filteredUnregistered.length"
              size="tiny"
              tertiary
              @click="toggleSelectAllVisible"
            >
              {{ allVisibleSelected ? "Clear visible" : `Select all (${filteredUnregistered.length})` }}
            </NButton>
          </div>

          <NInput
            v-if="unregistered.length > 4"
            v-model:value="search"
            size="small"
            clearable
            placeholder="Filter unregistered paths…"
            class="swagger__search"
          >
            <template #prefix><NIcon :component="SearchOutline" /></template>
          </NInput>

          <div v-if="filteredUnregistered.length" class="swagger__list">
            <div
              v-for="endpoint in filteredUnregistered"
              :key="keyOf(endpoint)"
              class="swagger__row"
              :class="{
                'swagger__row--readonly': readonly,
                'swagger__row--selected': selected.has(keyOf(endpoint))
              }"
              @click="toggle(endpoint)"
            >
              <NCheckbox
                v-if="!readonly"
                class="swagger__check"
                :checked="selected.has(keyOf(endpoint))"
                :focusable="false"
              />
              <MethodBadge :method="endpoint.method" />
              <code class="swagger__path">{{ endpoint.path }}</code>
            </div>
          </div>
          <NEmpty
            v-else
            size="small"
            :description="unregistered.length ? 'No paths match the filter' : 'Everything is in sync'"
          />
        </section>

        <section v-if="registeredInvalid.length" class="swagger__section">
          <NCollapse>
            <NCollapseItem name="invalid">
              <template #header>
                <span class="section-label">
                  Registered but missing in swagger ({{ registeredInvalid.length }})
                </span>
              </template>
              <p class="muted swagger__sub">
                These endpoints are no longer present in the swagger spec
              </p>
              <div class="swagger__list">
                <div
                  v-for="endpoint in registeredInvalid"
                  :key="keyOf(endpoint)"
                  class="swagger__row swagger__row--invalid"
                >
                  <MethodBadge :method="endpoint.method" />
                  <code class="swagger__path">{{ endpoint.path }}</code>
                  <NPopconfirm
                    v-if="!readonly"
                    @positive-click="removeRegisteredInvalid(endpoint)"
                  >
                    <template #trigger>
                      <NButton
                        class="danger-icon-button swagger__delete"
                        quaternary
                        circle
                        size="small"
                        type="error"
                        title="Delete"
                        :loading="deletingKey === keyOf(endpoint)"
                      >
                        <NIcon :component="TrashOutline" />
                      </NButton>
                    </template>
                    Delete endpoint "{{ endpoint.method }} {{ endpoint.path }}"?
                  </NPopconfirm>
                </div>
              </div>
            </NCollapseItem>
          </NCollapse>
        </section>
      </div>
    </NSpin>

    <template #footer>
      <div class="swagger__footer">
        <NButton tertiary :loading="loading" @click="load">Refresh</NButton>
        <NButton
          v-if="!readonly"
          type="primary"
          :disabled="selected.size === 0"
          :loading="adding"
          @click="addSelected"
        >
          Add {{ selected.size || "" }} selected
        </NButton>
      </div>
    </template>
  </NModal>
</template>

<style scoped>
:global(.swagger-modal) {
  width: min(720px, calc(100vw - 48px));
}

.swagger {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.swagger__alert {
  margin-bottom: 14px;
}

.swagger__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.swagger__sub {
  margin: 2px 0 0;
  font-size: 12px;
}

.swagger__search {
  margin-bottom: 10px;
}

.swagger__list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 340px;
  overflow-y: auto;
}

.swagger__row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-surface);
  cursor: pointer;
  transition: background-color 0.12s ease, border-color 0.12s ease;
}

.swagger__row:hover:not(.swagger__row--readonly):not(.swagger__row--invalid) {
  background: var(--c-hover);
}

.swagger__row--selected {
  border-color: var(--c-primary-border);
  background: var(--c-primary-soft);
}

.swagger__row--readonly {
  cursor: default;
}

.swagger__check {
  pointer-events: none;
}

.swagger__row--invalid {
  cursor: default;
  border-color: var(--c-warning);
  background: var(--c-warning-soft);
}

.swagger__delete {
  margin-left: auto;
  flex: none;
}

.swagger__path {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--c-text);
  overflow-wrap: anywhere;
}

.swagger__footer {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  width: 100%;
}
</style>
