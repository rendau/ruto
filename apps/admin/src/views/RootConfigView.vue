<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { onBeforeRouteLeave, useRoute } from "vue-router";
import {
  NAlert,
  NButton,
  NCheckbox,
  NIcon,
  NInput,
  NInputNumber,
  NSpin,
  NTag,
  useMessage
} from "naive-ui";
import {
  AddOutline,
  ChevronBackOutline,
  ChevronForwardOutline,
  RocketOutline,
  SaveOutline
} from "@vicons/ionicons5";
import { getRoot, setRoot } from "@/api/root";
import {
  emptyAuth,
  emptyCompression,
  emptyLogging,
  emptyRateLimit,
  emptyRootJwt,
  normalizeRootJwt
} from "@/api/normalize";
import { apiErrorMessage } from "@/api/http";
import { useRootStore } from "@/stores/root";
import { useAuthStore } from "@/stores/auth";
import { useSnapshotStore } from "@/stores/snapshot";
import {
  ROOT_SECTIONS,
  useContextNav,
  type RootSectionId
} from "@/composables/useContextNav";
import { useDeployPrompt } from "@/composables/useDeployPrompt";
import { arrayToLines, linesToArray } from "@/lib/forms";
import { rateLimitError } from "@/lib/rateLimit";
import { trustedClientsError } from "@/lib/ip";
import PageContainer from "@/components/common/PageContainer.vue";
import RecordCard from "@/components/common/RecordCard.vue";
import SectionCard from "@/components/common/SectionCard.vue";
import SwitchField from "@/components/common/SwitchField.vue";
import AuthEditor from "@/components/editors/AuthEditor.vue";
import CompressionEditor from "@/components/editors/CompressionEditor.vue";
import LoggingEditor from "@/components/editors/LoggingEditor.vue";
import RateLimitEditor from "@/components/editors/RateLimitEditor.vue";
import SeenOriginsPanel from "@/components/root/SeenOriginsPanel.vue";
import TrustedClientsEditor from "@/components/editors/TrustedClientsEditor.vue";
import VariableEditor from "@/components/editors/VariableEditor.vue";
import type { RootJwt, RootMain } from "@/api/types";

const route = useRoute();
const message = useMessage();
const rootStore = useRootStore();
const authStore = useAuthStore();
const snapshotStore = useSnapshotStore();
const contextNav = useContextNav();
const { notifySaved } = useDeployPrompt();
const canEdit = computed(() => authStore.isAdmin);

const loading = ref(false);
const saving = ref(false);
const deployingAfterSave = ref(false);
const loaded = ref(false);

function emptyRoot(): RootMain {
  return {
    base_url: "",
    cors: {
      enabled: false,
      allow_credentials: false,
      max_age: "",
      allow_origins: [],
      allow_methods: [],
      allow_headers: []
    },
    jwt: [],
    auth: emptyAuth(),
    logging: emptyLogging(),
    log_own_response_errors: false,
    variables: [],
    transform: { max_workers: 0 },
    compression: emptyCompression(),
    rate_limit: emptyRateLimit(),
    trusted_clients: []
  };
}

const model = reactive<RootMain>(emptyRoot());
const jwtProviders = ref<RootJwt[]>([]);
const jwtProviderNames = computed(() =>
  jwtProviders.value.map((item) => item.name.trim()).filter(Boolean)
);
const corsText = reactive({ origins: "", methods: "", headers: "" });

const baselineRoot = ref<RootMain | null>(null);
const baselineHashes = ref<Record<RootSectionId, string> | null>(null);

const authVariables = computed(() => model.variables);
const allowOriginLines = computed(() => linesToArray(corsText.origins));

function cleanProvider(item: RootJwt): RootJwt {
  return {
    name: item.name.trim(),
    jwk_url: item.jwk_url.trim(),
    issuer: item.issuer.trim(),
    internal_url: item.internal_url.trim()
  };
}

function buildPayload(): RootMain {
  return {
    ...model,
    jwt: jwtProviders.value.map(cleanProvider).filter((item) => item.jwk_url || item.issuer),
    cors: {
      ...model.cors,
      allow_origins: linesToArray(corsText.origins),
      allow_methods: linesToArray(corsText.methods),
      allow_headers: linesToArray(corsText.headers)
    }
  };
}

function computeSectionHashes(): Record<RootSectionId, string> {
  return {
    general: JSON.stringify({
      base_url: model.base_url,
      log_own_response_errors: model.log_own_response_errors,
      transform: model.transform
    }),
    cors: JSON.stringify({
      enabled: model.cors.enabled,
      allow_credentials: model.cors.allow_credentials,
      max_age: model.cors.max_age,
      origins: linesToArray(corsText.origins),
      methods: linesToArray(corsText.methods),
      headers: linesToArray(corsText.headers)
    }),
    jwt: JSON.stringify(jwtProviders.value.map(cleanProvider)),
    auth: JSON.stringify(model.auth),
    logging: JSON.stringify(model.logging),
    compression: JSON.stringify(model.compression),
    ratelimit: JSON.stringify(model.rate_limit),
    trusted: JSON.stringify(model.trusted_clients),
    variables: JSON.stringify(model.variables)
  };
}

const dirtySections = computed<RootSectionId[]>(() => {
  if (!loaded.value || !baselineHashes.value) return [];
  const current = computeSectionHashes();
  return ROOT_SECTIONS.map((s) => s.id).filter(
    (id) => current[id] !== baselineHashes.value![id]
  );
});

const hasUnsavedChanges = computed(() => canEdit.value && dirtySections.value.length > 0);

const dirtySectionLabels = computed(() =>
  dirtySections.value.map(
    (id) => ROOT_SECTIONS.find((sec) => sec.id === id)?.label ?? id
  )
);

function syncSummaries(): void {
  contextNav.setRootSummary(
    "general",
    model.base_url.trim() || "Base URL not set"
  );
  contextNav.setRootSummary(
    "cors",
    model.cors.enabled
      ? `Enabled · ${allowOriginLines.value.length} origin(s)`
      : "Disabled"
  );
  contextNav.setRootSummary(
    "jwt",
    jwtProviders.value.length
      ? `${jwtProviders.value.length} provider${jwtProviders.value.length === 1 ? "" : "s"}`
      : "No providers"
  );
  contextNav.setRootSummary(
    "auth",
    model.auth.enabled
      ? `Enabled · ${model.auth.methods.length} method(s)`
      : "Disabled"
  );
  contextNav.setRootSummary(
    "logging",
    model.logging.level ? `Level: ${model.logging.level}` : "Default"
  );
  contextNav.setRootSummary(
    "compression",
    model.compression.response === "off"
      ? "Response off"
      : model.compression.algorithms.length
        ? model.compression.algorithms.join(", ")
        : "Default"
  );
  contextNav.setRootSummary(
    "ratelimit",
    model.rate_limit.rules.length
      ? `${model.rate_limit.rules.length} global rule(s)`
      : "No rules"
  );
  contextNav.setRootSummary(
    "trusted",
    model.trusted_clients.length
      ? `${model.trusted_clients.length} network(s)`
      : "None"
  );
  contextNav.setRootSummary(
    "variables",
    model.variables.length ? `${model.variables.length} key(s)` : "No variables"
  );
}

watch(
  dirtySections,
  (list) => {
    contextNav.setRootDirtySections(list);
    syncSummaries();
  },
  { immediate: true }
);

// Section visibility & prev/next navigation
const activeSectionIndex = computed(() =>
  ROOT_SECTIONS.findIndex((s) => s.id === contextNav.rootSection.value)
);
const prevSection = computed(() =>
  activeSectionIndex.value > 0 ? ROOT_SECTIONS[activeSectionIndex.value - 1] : null
);
const nextSection = computed(() =>
  activeSectionIndex.value >= 0 && activeSectionIndex.value < ROOT_SECTIONS.length - 1
    ? ROOT_SECTIONS[activeSectionIndex.value + 1]
    : null
);

function isSectionVisible(id: RootSectionId): boolean {
  return contextNav.rootShowAll.value || contextNav.rootSection.value === id;
}

function goSection(id: RootSectionId): void {
  contextNav.setRootSection(id);
}

function applyRootState(root: RootMain): void {
  Object.assign(model, JSON.parse(JSON.stringify(root)) as RootMain);
  jwtProviders.value = model.jwt.map((item) => normalizeRootJwt(item));
  corsText.origins = arrayToLines(model.cors.allow_origins);
  corsText.methods = arrayToLines(model.cors.allow_methods);
  corsText.headers = arrayToLines(model.cors.allow_headers);
  baselineRoot.value = JSON.parse(JSON.stringify(root)) as RootMain;
  baselineHashes.value = computeSectionHashes();
  loaded.value = true;
  syncSummaries();
}

function discardChanges(): void {
  if (!baselineRoot.value) return;
  applyRootState(baselineRoot.value);
  message.info("Unsaved changes discarded");
}

function addAllowOrigin(origin: string): void {
  if (allowOriginLines.value.includes(origin)) return;
  corsText.origins = [...allowOriginLines.value, origin].join("\n");
}

async function load(): Promise<void> {
  loading.value = true;
  try {
    const root = await getRoot();
    applyRootState(root);
    rootStore.setRoot(root);
    void rootStore.loadJwtKids(jwtProviderUrls());
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to load root configuration"));
  } finally {
    loading.value = false;
  }
}

function jwtProviderUrls(): string[] {
  return jwtProviders.value.map((item) => item.jwk_url).filter(Boolean);
}

function addJwtProvider(): void {
  jwtProviders.value.push(emptyRootJwt());
}

function removeJwtProvider(index: number): void {
  jwtProviders.value.splice(index, 1);
}

let kidTimer: ReturnType<typeof setTimeout> | undefined;
watch(
  () => jwtProviderUrls().join("\n"),
  () => {
    clearTimeout(kidTimer);
    kidTimer = setTimeout(() => void rootStore.loadJwtKids(jwtProviderUrls()), 400);
  }
);

watch(
  () => route.query.section,
  (sec) => {
    if (typeof sec === "string" && ROOT_SECTIONS.some((s) => s.id === sec)) {
      contextNav.setRootSection(sec as RootSectionId);
    }
  },
  { immediate: true }
);

async function save(andDeploy = false): Promise<void> {
  if (!canEdit.value) return;
  const rlErr = rateLimitError(model.rate_limit);
  if (rlErr) {
    contextNav.setRootSection("ratelimit");
    message.error(rlErr);
    return;
  }
  const tcErr = trustedClientsError(model.trusted_clients);
  if (tcErr) {
    contextNav.setRootSection("trusted");
    message.error(tcErr);
    return;
  }
  saving.value = true;
  deployingAfterSave.value = andDeploy;
  try {
    const payload = buildPayload();
    await setRoot(payload);
    applyRootState(payload);
    rootStore.setRoot(payload);
    void rootStore.loadJwtKids(jwtProviderUrls());

    if (andDeploy && authStore.canDeploy) {
      await snapshotStore.deploy();
      message.success("Root configuration saved and deployed");
    } else {
      notifySaved("Root configuration saved");
    }
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to save configuration"));
  } finally {
    saving.value = false;
    deployingAfterSave.value = false;
  }
}

onBeforeRouteLeave(() => {
  if (!hasUnsavedChanges.value) return true;
  return window.confirm("You have unsaved changes in Root configuration. Leave without saving?");
});

onMounted(load);

onBeforeUnmount(() => {
  clearTimeout(kidTimer);
  contextNav.setRootDirtySections([]);
});
</script>

<template>
  <PageContainer :width="980" class="root-page">
    <div class="page-head">
      <div>
        <h1 class="page-head__title">Root configuration</h1>
        <p class="page-head__sub muted">Global gateway defaults inherited by every application</p>
      </div>
      <div class="page-head__actions">
        <NTag v-if="hasUnsavedChanges" size="small" :bordered="false" type="warning">
          {{ dirtySections.length }} modified
        </NTag>
        <NButton
          v-if="canEdit"
          type="primary"
          :disabled="!hasUnsavedChanges && loaded"
          :loading="saving && !deployingAfterSave"
          @click="save(false)"
        >
          <template #icon><NIcon :component="SaveOutline" /></template>
          Save
        </NButton>
      </div>
    </div>

    <NAlert v-if="!canEdit" type="info" :bordered="false">
      Read-only — administrator rights are required to edit the root configuration.
    </NAlert>

    <NSpin :show="loading">
      <div class="sections" :class="{ 'is-locked': !canEdit }">
        <SectionCard v-if="isSectionVisible('general')" title="General">
          <label class="field">
            <span class="field__label">Base URL</span>
            <NInput v-model:value="model.base_url" placeholder="https://api.example.com" />
          </label>
          <NCheckbox v-model:checked="model.log_own_response_errors" class="general__check">
            Log gateway's own response errors
          </NCheckbox>
          <label class="field general__workers">
            <span class="field__label">
              Transform max workers (default cap on concurrent runtimes per endpoint script; 0 = engine default)
            </span>
            <NInputNumber
              :value="model.transform.max_workers"
              :min="0"
              :step="1"
              @update:value="(value: number | null) => (model.transform.max_workers = Math.max(0, Math.trunc(value || 0)))"
            />
          </label>
        </SectionCard>

        <SectionCard v-if="isSectionVisible('cors')" title="CORS & Seen Origins">
          <div class="cors__switches">
            <SwitchField v-model="model.cors.enabled" label="CORS enabled" />
            <NCheckbox v-model:checked="model.cors.allow_credentials">Allow credentials</NCheckbox>
          </div>
          <template v-if="model.cors.enabled">
            <label class="field">
              <span class="field__label">Max age</span>
              <NInput v-model:value="model.cors.max_age" placeholder="e.g. 86400 or 24h" />
            </label>
            <div class="cors__grid">
              <label class="field">
                <span class="field__label">
                  Allow origins (one per line: https://app.example.com, https://*.example.com, *)
                </span>
                <NInput
                  v-model:value="corsText.origins"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 8 }"
                  placeholder="https://app.example.com"
                />
              </label>
              <label class="field">
                <span class="field__label">Allow methods (one per line)</span>
                <NInput
                  v-model:value="corsText.methods"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 8 }"
                  placeholder="GET"
                />
              </label>
              <label class="field">
                <span class="field__label">Allow headers (one per line)</span>
                <NInput
                  v-model:value="corsText.headers"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 8 }"
                  placeholder="Authorization"
                />
              </label>
            </div>
          </template>
          <SeenOriginsPanel
            :allow-origins="allowOriginLines"
            :cors-enabled="model.cors.enabled"
            :readonly="!canEdit"
            @add="addAllowOrigin"
          />
        </SectionCard>

        <SectionCard
          v-if="isSectionVisible('jwt')"
          title="JWT providers"
          description="Who signs the tokens JWT auth trusts: the gateway verifies bearer tokens by each provider's keys. With an issuer the gateway reads keys from OpenID discovery."
        >
          <div class="providers">
            <RecordCard
              v-for="(value, index) in jwtProviders"
              :key="index"
              remove-label="Remove provider"
              @remove="removeJwtProvider(index)"
            >
              <template #head>
                <span class="muted">{{ index + 1 }}</span>
                <span class="provider__name" :class="{ muted: !value.name.trim() }">
                  {{ value.name.trim() || "no name" }}
                </span>
                <span class="provider__url mono">
                  {{ value.issuer.trim() || value.jwk_url.trim() }}
                </span>
              </template>
              <div class="provider-row">
                <label class="field provider-row__name">
                  <span class="field__label">Name</span>
                  <NInput v-model:value="value.name" placeholder="e.g. corp" />
                </label>
                <label class="field provider-row__field">
                  <span class="field__label">JWKS url (optional with an issuer)</span>
                  <NInput
                    v-model:value="value.jwk_url"
                    placeholder="e.g. https://issuer/.well-known/jwks.json"
                  />
                </label>
              </div>
              <div class="provider-row">
                <label class="field provider-row__field">
                  <span class="field__label">Issuer (keys from its discovery document)</span>
                  <NInput
                    v-model:value="value.issuer"
                    placeholder="e.g. https://id.example.com/realms/corp"
                  />
                </label>
                <label class="field provider-row__field">
                  <span class="field__label">Internal url (issuer address inside the cluster)</span>
                  <NInput
                    v-model:value="value.internal_url"
                    placeholder="e.g. http://keycloak:8080/realms/corp"
                  />
                </label>
              </div>
            </RecordCard>
            <NButton dashed block @click="addJwtProvider()">
              <template #icon><NIcon :component="AddOutline" /></template>
              Add provider
            </NButton>
          </div>
          <div v-if="rootStore.jwtKids.length" class="kids">
            <span class="muted kids__label">Available KIDs:</span>
            <NTag
              v-for="kid in rootStore.jwtKids"
              :key="kid"
              size="small"
              :bordered="false"
              type="info"
            >
              {{ kid }}
            </NTag>
          </div>
        </SectionCard>

        <SectionCard v-if="isSectionVisible('auth')" title="Authentication">
          <AuthEditor
            v-model="model.auth"
            :jwt-provider-options="jwtProviderNames"
            :jwt-kid-options="rootStore.jwtKids"
            :variable-options="authVariables"
            hide-mode
          />
        </SectionCard>

        <SectionCard v-if="isSectionVisible('logging')" title="Logging">
          <LoggingEditor v-model="model.logging" hide-mode />
        </SectionCard>

        <SectionCard
          v-if="isSectionVisible('compression')"
          title="Compression"
          description="Defaults for every application: what the gateway asks the backend for and how it compresses responses to clients"
        >
          <CompressionEditor v-model="model.compression" root />
        </SectionCard>

        <SectionCard
          v-if="isSectionVisible('ratelimit')"
          title="Rate limit"
          description="Request limits for the whole gateway: a Root rule counts a client's requests across every application"
        >
          <RateLimitEditor v-model="model.rate_limit" root />
        </SectionCard>

        <SectionCard
          v-if="isSectionVisible('trusted')"
          title="Trusted clients"
          description="Clients the gateway never rate-limits and never blocks, e.g. your own back office or 1C server"
        >
          <TrustedClientsEditor v-model="model.trusted_clients" />
        </SectionCard>

        <SectionCard
          v-if="isSectionVisible('variables')"
          title="Variables"
          description="Global variables inherited by every application"
        >
          <VariableEditor v-model="model.variables" />
        </SectionCard>
      </div>
    </NSpin>

    <!-- Prev / Next section stepper in single-section mode -->
    <div v-if="!contextNav.rootShowAll.value" class="section-stepper">
      <NButton
        v-if="prevSection"
        quaternary
        size="small"
        @click="goSection(prevSection.id)"
      >
        <template #icon><NIcon :component="ChevronBackOutline" /></template>
        {{ prevSection.label }}
      </NButton>
      <span v-else />
      <NButton
        v-if="nextSection"
        quaternary
        size="small"
        icon-placement="right"
        @click="goSection(nextSection.id)"
      >
        <template #icon><NIcon :component="ChevronForwardOutline" /></template>
        {{ nextSection.label }}
      </NButton>
    </div>

    <!-- Sticky Save Bar when there are unsaved edits -->
    <Transition name="page">
      <div v-if="hasUnsavedChanges" class="sticky-save">
        <div class="sticky-save__info">
          <span class="sticky-save__dot" />
          <span>
            Unsaved changes in <strong>{{ dirtySectionLabels.join(", ") }}</strong>
          </span>
        </div>
        <div class="sticky-save__actions">
          <NButton size="small" quaternary :disabled="saving" @click="discardChanges">
            Discard
          </NButton>
          <NButton
            size="small"
            secondary
            :loading="saving && !deployingAfterSave"
            :disabled="saving"
            @click="save(false)"
          >
            <template #icon><NIcon :component="SaveOutline" /></template>
            Save
          </NButton>
          <NButton
            v-if="authStore.canDeploy"
            size="small"
            type="primary"
            :loading="saving && deployingAfterSave"
            :disabled="saving"
            @click="save(true)"
          >
            <template #icon><NIcon :component="RocketOutline" /></template>
            Save &amp; Deploy
          </NButton>
        </div>
      </div>
    </Transition>
  </PageContainer>
</template>

<style scoped>
.root-page {
  padding-bottom: 84px;
}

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

.page-head__actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.sections {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field__label {
  font-size: 12px;
  color: var(--c-text-3);
}

.general__check {
  margin-top: 14px;
}

.general__workers {
  margin-top: 16px;
  max-width: 360px;
}

.cors__switches {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 16px;
}

.cors__grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 14px;
  margin-top: 14px;
}

.kids {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 14px;
}

.kids__label {
  font-size: 12px;
}

.providers {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.provider__name {
  font-weight: 600;
  white-space: nowrap;
}

.provider__url {
  flex: 1 1 0;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  color: var(--c-text-3);
}

.provider-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.provider-row__name {
  flex: 0 0 200px;
}

.provider-row__field {
  flex: 1 1 0;
  min-width: 0;
}

.section-stepper {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.sticky-save {
  position: sticky;
  bottom: 16px;
  z-index: 8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 11px 16px;
  border-radius: 12px;
  border: 1px solid var(--c-warning);
  background: var(--c-surface);
  box-shadow: var(--shadow-lg);
}

.sticky-save__info {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 13px;
  color: var(--c-text);
}

.sticky-save__dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: var(--c-warning);
  flex-shrink: 0;
}

.sticky-save__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

@media (max-width: 760px) {
  .cors__grid {
    grid-template-columns: 1fr;
  }

  .provider-row {
    flex-direction: column;
  }

  .provider-row__name {
    flex: 1 1 auto;
  }
}
</style>
