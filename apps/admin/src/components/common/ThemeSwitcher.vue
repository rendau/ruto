<script setup lang="ts">
import { computed, ref } from "vue";
import { NIcon, NPopover } from "naive-ui";
import { CheckmarkOutline, ColorPaletteOutline } from "@vicons/ionicons5";
import { THEMES, getThemePreset, type ThemeId } from "@/theme";
import { useUiStore } from "@/stores/ui";

withDefaults(defineProps<{ compact?: boolean }>(), { compact: false });

const uiStore = useUiStore();
const open = ref(false);

const activePreset = computed(() => getThemePreset(uiStore.themeId));
const lightThemes = THEMES.filter((item) => !item.isDark);
const darkThemes = THEMES.filter((item) => item.isDark);

function pick(id: ThemeId): void {
  uiStore.setTheme(id);
  open.value = false;
}
</script>

<template>
  <NPopover
    v-model:show="open"
    trigger="click"
    placement="bottom-end"
    :show-arrow="false"
    style="padding: 10px; width: 268px"
  >
    <template #trigger>
      <button
        type="button"
        class="theme-trigger"
        :class="{ 'theme-trigger--compact': compact }"
        :title="`Theme: ${activePreset.name}`"
      >
        <span class="theme-trigger__dots" aria-hidden="true">
          <span
            v-for="(color, idx) in activePreset.swatches"
            :key="idx"
            class="theme-trigger__dot"
            :style="{ background: color }"
          />
        </span>
        <span v-if="!compact" class="theme-trigger__name">{{ activePreset.name }}</span>
        <NIcon v-else :component="ColorPaletteOutline" :size="15" />
      </button>
    </template>

    <div class="theme-menu">
      <div class="theme-menu__section">Soft light themes</div>
      <div class="theme-menu__list">
        <button
          v-for="item in lightThemes"
          :key="item.id"
          type="button"
          class="theme-opt"
          :class="{ 'theme-opt--active': item.id === uiStore.themeId }"
          @click="pick(item.id)"
        >
          <span class="theme-opt__swatches" aria-hidden="true">
            <span
              v-for="(color, idx) in item.swatches"
              :key="idx"
              class="theme-opt__swatch"
              :style="{ background: color }"
            />
          </span>
          <span class="theme-opt__info">
            <span class="theme-opt__name">{{ item.name }}</span>
            <span class="theme-opt__desc">{{ item.tagline }}</span>
          </span>
          <NIcon
            v-if="item.id === uiStore.themeId"
            :component="CheckmarkOutline"
            class="theme-opt__check"
            :size="15"
          />
        </button>
      </div>

      <div class="theme-menu__section theme-menu__section--spaced">Dark theme</div>
      <div class="theme-menu__list">
        <button
          v-for="item in darkThemes"
          :key="item.id"
          type="button"
          class="theme-opt"
          :class="{ 'theme-opt--active': item.id === uiStore.themeId }"
          @click="pick(item.id)"
        >
          <span class="theme-opt__swatches" aria-hidden="true">
            <span
              v-for="(color, idx) in item.swatches"
              :key="idx"
              class="theme-opt__swatch"
              :style="{ background: color }"
            />
          </span>
          <span class="theme-opt__info">
            <span class="theme-opt__name">{{ item.name }}</span>
            <span class="theme-opt__desc">{{ item.tagline }}</span>
          </span>
          <NIcon
            v-if="item.id === uiStore.themeId"
            :component="CheckmarkOutline"
            class="theme-opt__check"
            :size="15"
          />
        </button>
      </div>
    </div>
  </NPopover>
</template>

<style scoped>
.theme-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 30px;
  padding: 0 10px 0 8px;
  border-radius: 8px;
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-text-2);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, color 0.14s ease;
}

.theme-trigger:hover {
  border-color: var(--c-border-strong);
  color: var(--c-text);
  background: var(--c-surface-2);
}

.theme-trigger--compact {
  padding: 0 8px;
}

.theme-trigger__dots {
  display: inline-flex;
  align-items: center;
}

.theme-trigger__dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  border: 1px solid var(--c-border-strong);
  margin-left: -3px;
}

.theme-trigger__dot:first-child {
  margin-left: 0;
}

.theme-trigger__name {
  white-space: nowrap;
}

.theme-menu {
  display: flex;
  flex-direction: column;
}

.theme-menu__section {
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--c-text-3);
  padding: 2px 6px 6px;
}

.theme-menu__section--spaced {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--c-border);
}

.theme-menu__list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.theme-opt {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 7px 8px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--c-text);
  text-align: left;
  cursor: pointer;
  transition: background-color 0.12s ease, border-color 0.12s ease;
}

.theme-opt:hover {
  background: var(--c-hover);
}

.theme-opt--active {
  background: var(--c-primary-soft);
  border-color: var(--c-primary-border);
}

.theme-opt__swatches {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
}

.theme-opt__swatch {
  width: 12px;
  height: 12px;
  border-radius: 999px;
  border: 1px solid var(--c-border-strong);
  margin-left: -4px;
}

.theme-opt__swatch:first-child {
  margin-left: 0;
}

.theme-opt__info {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1 1 auto;
}

.theme-opt__name {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
}

.theme-opt__desc {
  font-size: 11px;
  color: var(--c-text-3);
  line-height: 1.3;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.theme-opt__check {
  color: var(--c-primary);
  flex-shrink: 0;
}
</style>
