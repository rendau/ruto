<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import {
  NButton,
  NForm,
  NFormItem,
  NInput,
  NTag,
  useMessage,
  type FormInst,
  type FormRules
} from "naive-ui";
import { storeToRefs } from "pinia";
import { useAuthStore } from "@/stores/auth";
import { useUiStore } from "@/stores/ui";
import { apiErrorMessage } from "@/api/http";
import { THEMES, type ThemeId } from "@/theme";
import PageContainer from "@/components/common/PageContainer.vue";
import SectionCard from "@/components/common/SectionCard.vue";
import StatusTag from "@/components/common/StatusTag.vue";

const message = useMessage();
const router = useRouter();
const authStore = useAuthStore();
const uiStore = useUiStore();
const { profile, isAdmin } = storeToRefs(authStore);

const formRef = ref<FormInst | null>(null);
const saving = ref(false);
const model = reactive({ name: profile.value?.name ?? "", password: "", currentPassword: "" });

const rules: FormRules = {
  name: [{ required: true, message: "Name is required", trigger: ["blur", "input"] }],
  password: [{ min: 6, message: "At least 6 characters", trigger: ["blur", "input"] }],
  currentPassword: [
    {
      validator: () => !model.password || model.currentPassword !== "",
      message: "Enter your current password to set a new one",
      trigger: ["blur", "input"]
    }
  ]
};

const accessLabel = computed(() => {
  if (!profile.value) return "—";
  if (profile.value.is_admin || profile.value.all_apps) return "All applications";
  return profile.value.app_ids.length
    ? `${profile.value.app_ids.length} application(s)`
    : "No applications";
});

function pickTheme(id: ThemeId): void {
  uiStore.setTheme(id);
}

async function save(): Promise<void> {
  try {
    await formRef.value?.validate();
  } catch {
    return;
  }
  saving.value = true;
  try {
    await authStore.updateProfile({
      name: model.name,
      ...(model.password
        ? { password: model.password, current_password: model.currentPassword }
        : {})
    });
    model.password = "";
    model.currentPassword = "";
    message.success("Profile updated");
  } catch (error) {
    message.error(apiErrorMessage(error, "Failed to update profile"));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <PageContainer :width="720">
    <div class="page-head">
      <h1 class="page-head__title">Profile</h1>
    </div>

    <SectionCard v-if="profile" title="Account">
      <div class="account">
        <div class="account__row">
          <span class="account__label">Username</span>
          <span class="mono">{{ profile.username }}</span>
        </div>
        <div class="account__row">
          <span class="account__label">Role</span>
          <NTag size="small" :bordered="false" :type="profile.is_admin ? 'success' : 'default'">
            {{ profile.is_admin ? "Administrator" : "User" }}
          </NTag>
        </div>
        <div class="account__row">
          <span class="account__label">Status</span>
          <StatusTag :active="profile.active" />
        </div>
        <div class="account__row">
          <span class="account__label">Access</span>
          <span>{{ accessLabel }}</span>
        </div>
      </div>
    </SectionCard>

    <SectionCard
      title="Appearance"
      description="Soft eye-friendly light themes and Studio Dark — saved per browser"
    >
      <div class="themes-grid">
        <button
          v-for="preset in THEMES"
          :key="preset.id"
          type="button"
          class="theme-card"
          :class="{ 'theme-card--active': uiStore.themeId === preset.id }"
          @click="pickTheme(preset.id)"
        >
          <div class="theme-card__preview" :style="{ background: preset.tokens.bg }">
            <span class="theme-card__rail" :style="{ background: preset.tokens.railBg }" />
            <span class="theme-card__surface" :style="{ background: preset.tokens.surface }">
              <span class="theme-card__accent" :style="{ background: preset.tokens.primary }" />
            </span>
          </div>
          <div class="theme-card__meta">
            <span class="theme-card__name">{{ preset.name }}</span>
            <span class="theme-card__desc muted">{{ preset.tagline }}</span>
          </div>
        </button>
      </div>
    </SectionCard>

    <SectionCard title="Edit profile">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="top">
        <NFormItem label="Name" path="name">
          <NInput v-model:value="model.name" placeholder="Your name" />
        </NFormItem>
        <NFormItem label="New password (leave empty to keep)" path="password">
          <NInput
            v-model:value="model.password"
            type="password"
            show-password-on="click"
            placeholder="Unchanged"
          />
        </NFormItem>
        <NFormItem v-if="model.password" label="Current password" path="currentPassword">
          <NInput
            v-model:value="model.currentPassword"
            type="password"
            show-password-on="click"
            placeholder="Required to set a new password"
            :input-props="{ autocomplete: 'current-password' }"
          />
        </NFormItem>
        <NButton type="primary" :loading="saving" @click="save">Save changes</NButton>
      </NForm>
    </SectionCard>

    <SectionCard
      v-if="isAdmin"
      title="API keys &amp; OAuth integrations"
      description="Moved to Users &amp; Access so agent credentials live alongside user management"
    >
      <div class="access-links">
        <NButton secondary @click="router.push({ name: 'users', query: { tab: 'api-keys' } })">
          Manage API keys →
        </NButton>
        <NButton secondary @click="router.push({ name: 'users', query: { tab: 'oauth' } })">
          Manage OAuth apps →
        </NButton>
      </div>
    </SectionCard>
  </PageContainer>
</template>

<style scoped>
.page-head__title {
  margin: 0;
  font-size: 21px;
  font-weight: 700;
}

.account {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.account__row {
  display: grid;
  grid-template-columns: 120px 1fr;
  align-items: center;
}

.account__label {
  font-size: 12.5px;
  color: var(--c-text-3);
}

.themes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 10px;
}

.theme-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
  border-radius: 10px;
  border: 1px solid var(--c-border);
  background: var(--c-surface-2);
  color: var(--c-text);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.14s ease, transform 0.12s ease;
}

.theme-card:hover {
  border-color: var(--c-border-strong);
  transform: translateY(-1px);
}

.theme-card--active {
  border-color: var(--c-primary);
  box-shadow: 0 0 0 1px var(--c-primary);
}

.theme-card__preview {
  display: flex;
  height: 44px;
  border-radius: 7px;
  border: 1px solid var(--c-border);
  overflow: hidden;
  padding: 5px;
  gap: 5px;
}

.theme-card__rail {
  width: 12px;
  border-radius: 4px;
  flex-shrink: 0;
}

.theme-card__surface {
  flex: 1 1 auto;
  border-radius: 4px;
  padding: 6px;
  display: flex;
  align-items: flex-end;
  justify-content: flex-end;
}

.theme-card__accent {
  width: 24px;
  height: 7px;
  border-radius: 999px;
}

.theme-card__meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.theme-card__name {
  font-size: 13px;
  font-weight: 600;
}

.theme-card__desc {
  font-size: 11px;
  line-height: 1.35;
}

.access-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
</style>
