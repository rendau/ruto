<script setup lang="ts">
import { computed, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import { getNaiveTheme, getThemeOverrides } from "@/theme";
import { useAuthStore } from "@/stores/auth";
import { useUiStore } from "@/stores/ui";
import NaiveBridge from "@/components/common/NaiveBridge.vue";

const router = useRouter();
const authStore = useAuthStore();
const uiStore = useUiStore();

const naiveTheme = computed(() => getNaiveTheme(uiStore.themeId));
const themeOverrides = computed(() => getThemeOverrides(uiStore.themeId));

function onAuthRequired(): void {
  authStore.logout();
  const current = router.currentRoute.value;
  if (current.name === "login") {
    return;
  }
  void router.push({ name: "login", query: { redirect: current.fullPath } });
}

onMounted(() => {
  window.addEventListener("auth:required", onAuthRequired);
});

onUnmounted(() => {
  window.removeEventListener("auth:required", onAuthRequired);
});
</script>

<template>
  <n-config-provider :theme="naiveTheme" :theme-overrides="themeOverrides">
    <n-global-style />
    <n-loading-bar-provider>
      <n-message-provider placement="top-right" :max="4">
        <n-dialog-provider>
          <n-notification-provider>
            <NaiveBridge>
              <router-view />
            </NaiveBridge>
          </n-notification-provider>
        </n-dialog-provider>
      </n-message-provider>
    </n-loading-bar-provider>
  </n-config-provider>
</template>
