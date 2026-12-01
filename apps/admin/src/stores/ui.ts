import { defineStore } from "pinia";
import { ref } from "vue";
import {
  DEFAULT_THEME_ID,
  applyThemeToDom,
  isThemeId,
  type ThemeId
} from "@/theme";

const WIDTH_STORAGE_KEY = "ruto_admin_sidebar_width";
const THEME_STORAGE_KEY = "ruto_admin_theme";
const LAST_APP_STORAGE_KEY = "ruto_admin_last_app_id";

export const SIDEBAR_MIN_WIDTH = 228;
export const SIDEBAR_MAX_WIDTH = 400;
const SIDEBAR_DEFAULT_WIDTH = 264;

function clamp(value: number): number {
  return Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(value)));
}

function readStoredWidth(): number {
  const stored = Number(localStorage.getItem(WIDTH_STORAGE_KEY) || "");
  if (Number.isFinite(stored) && stored >= SIDEBAR_MIN_WIDTH && stored <= SIDEBAR_MAX_WIDTH) {
    return stored;
  }
  return SIDEBAR_DEFAULT_WIDTH;
}

function readStoredTheme(): ThemeId {
  const stored = localStorage.getItem(THEME_STORAGE_KEY) || "";
  return isThemeId(stored) ? stored : DEFAULT_THEME_ID;
}

export const useUiStore = defineStore("ui", () => {
  const sidebarWidth = ref(readStoredWidth());
  const mobileSidebarOpen = ref(false);
  const commandPaletteOpen = ref(false);
  const themeId = ref<ThemeId>(readStoredTheme());
  const lastAppId = ref<string>(localStorage.getItem(LAST_APP_STORAGE_KEY) || "");

  // Apply persisted theme immediately on store bootstrap so initial paint matches.
  applyThemeToDom(themeId.value);

  function setSidebarWidth(width: number): void {
    const clamped = clamp(width);
    sidebarWidth.value = clamped;
    localStorage.setItem(WIDTH_STORAGE_KEY, String(clamped));
  }

  function setTheme(id: ThemeId): void {
    themeId.value = id;
    localStorage.setItem(THEME_STORAGE_KEY, id);
    applyThemeToDom(id);
  }

  function setLastAppId(id: string): void {
    lastAppId.value = id;
    if (id) {
      localStorage.setItem(LAST_APP_STORAGE_KEY, id);
    } else {
      localStorage.removeItem(LAST_APP_STORAGE_KEY);
    }
  }

  function openMobileSidebar(): void {
    mobileSidebarOpen.value = true;
  }

  function closeMobileSidebar(): void {
    mobileSidebarOpen.value = false;
  }

  function openCommandPalette(): void {
    commandPaletteOpen.value = true;
  }

  function closeCommandPalette(): void {
    commandPaletteOpen.value = false;
  }

  function toggleCommandPalette(): void {
    commandPaletteOpen.value = !commandPaletteOpen.value;
  }

  return {
    sidebarWidth,
    mobileSidebarOpen,
    commandPaletteOpen,
    themeId,
    lastAppId,
    setSidebarWidth,
    setTheme,
    setLastAppId,
    openMobileSidebar,
    closeMobileSidebar,
    openCommandPalette,
    closeCommandPalette,
    toggleCommandPalette
  };
});
