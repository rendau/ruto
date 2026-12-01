import { darkTheme, type GlobalTheme, type GlobalThemeOverrides } from "naive-ui";

export type ThemeId = "sand" | "sage" | "mist" | "oat" | "dark";

export const DEFAULT_THEME_ID: ThemeId = "sand";

export interface ThemeTokens {
  bg: string;
  railBg: string;
  bgSoft: string;
  surface: string;
  surface2: string;
  surface3: string;
  inputBg: string;
  codeBg: string;
  border: string;
  borderStrong: string;
  hover: string;
  hoverStrong: string;
  primary: string;
  primaryHover: string;
  primaryPressed: string;
  primarySoft: string;
  primaryBorder: string;
  primaryFg: string;
  teal: string;
  text: string;
  text2: string;
  text3: string;
  success: string;
  successSoft: string;
  warning: string;
  warningSoft: string;
  error: string;
  errorSoft: string;
  info: string;
  infoSoft: string;
  recordHead: string;
  recordBorder: string;
  diffBeforeBg: string;
  diffAfterBg: string;
  shadowMd: string;
  shadowLg: string;
  scrollbar: string;
  scrollbarHover: string;
  badgeGetBg: string;
  badgeGetFg: string;
  badgePostBg: string;
  badgePostFg: string;
  badgePutBg: string;
  badgePutFg: string;
  badgePatchBg: string;
  badgePatchFg: string;
  badgeDeleteBg: string;
  badgeDeleteFg: string;
  badgeGrpcBg: string;
  badgeGrpcFg: string;
}

export interface ThemePreset {
  id: ThemeId;
  name: string;
  tagline: string;
  isDark: boolean;
  swatches: [string, string, string];
  tokens: ThemeTokens;
}

const LIGHT_BADGES = {
  badgeGetBg: "rgba(22, 138, 108, 0.14)",
  badgeGetFg: "#126b54",
  badgePostBg: "rgba(26, 114, 178, 0.14)",
  badgePostFg: "#175b8e",
  badgePutBg: "rgba(180, 108, 16, 0.15)",
  badgePutFg: "#945408",
  badgePatchBg: "rgba(124, 78, 186, 0.14)",
  badgePatchFg: "#6639a3",
  badgeDeleteBg: "rgba(196, 62, 68, 0.14)",
  badgeDeleteFg: "#a62b31",
  badgeGrpcBg: "rgba(18, 132, 136, 0.14)",
  badgeGrpcFg: "#0f686b"
};

const DARK_BADGES = {
  badgeGetBg: "rgba(74, 222, 158, 0.15)",
  badgeGetFg: "#63e2b7",
  badgePostBg: "rgba(56, 189, 248, 0.16)",
  badgePostFg: "#7dd3fc",
  badgePutBg: "rgba(242, 201, 125, 0.16)",
  badgePutFg: "#f2c97d",
  badgePatchBg: "rgba(196, 160, 244, 0.16)",
  badgePatchFg: "#d1b3ff",
  badgeDeleteBg: "rgba(240, 125, 125, 0.16)",
  badgeDeleteFg: "#f48f8f",
  badgeGrpcBg: "rgba(94, 234, 212, 0.15)",
  badgeGrpcFg: "#5eead4"
};

export const THEMES: readonly ThemePreset[] = [
  {
    id: "sand",
    name: "Warm Sand",
    tagline: "Тёплый песок и кремовый пергамент",
    isDark: false,
    swatches: ["#ece6da", "#f5f0e6", "#1d7a6c"],
    tokens: {
      bg: "#ece6da",
      railBg: "#dfd7c7",
      bgSoft: "#e6dfd2",
      surface: "#f5f0e6",
      surface2: "#eae3d5",
      surface3: "#dfd6c5",
      inputBg: "#faf6ee",
      codeBg: "#e3dccd",
      border: "rgba(48, 38, 24, 0.11)",
      borderStrong: "rgba(48, 38, 24, 0.21)",
      hover: "rgba(48, 38, 24, 0.045)",
      hoverStrong: "rgba(48, 38, 24, 0.09)",
      primary: "#1d7a6c",
      primaryHover: "#166559",
      primaryPressed: "#115349",
      primarySoft: "rgba(29, 122, 108, 0.13)",
      primaryBorder: "rgba(29, 122, 108, 0.34)",
      primaryFg: "#f8f5ef",
      teal: "#1a756b",
      text: "#25211b",
      text2: "#544c41",
      text3: "#766c5f",
      success: "#1e7c64",
      successSoft: "rgba(30, 124, 100, 0.13)",
      warning: "#a8620c",
      warningSoft: "rgba(184, 114, 20, 0.14)",
      error: "#bc3c42",
      errorSoft: "rgba(188, 60, 66, 0.12)",
      info: "#246a96",
      infoSoft: "rgba(36, 106, 150, 0.13)",
      recordHead: "#e6ded0",
      recordBorder: "rgba(48, 38, 24, 0.16)",
      diffBeforeBg: "rgba(188, 60, 66, 0.09)",
      diffAfterBg: "rgba(30, 124, 100, 0.10)",
      shadowMd: "0 6px 20px rgba(48, 38, 24, 0.09)",
      shadowLg: "0 16px 40px rgba(48, 38, 24, 0.14)",
      scrollbar: "rgba(84, 76, 65, 0.26)",
      scrollbarHover: "rgba(84, 76, 65, 0.44)",
      ...LIGHT_BADGES
    }
  },
  {
    id: "sage",
    name: "Soft Sage",
    tagline: "Приглушённый шалфей и эвкалипт",
    isDark: false,
    swatches: ["#e2ebe5", "#edf3ef", "#1d6f5c"],
    tokens: {
      bg: "#e2ebe5",
      railBg: "#d4e1d9",
      bgSoft: "#dbe6df",
      surface: "#edf3ef",
      surface2: "#e1eae4",
      surface3: "#d4e0d8",
      inputBg: "#f3f8f5",
      codeBg: "#d9e4dd",
      border: "rgba(24, 52, 39, 0.11)",
      borderStrong: "rgba(24, 52, 39, 0.21)",
      hover: "rgba(24, 52, 39, 0.045)",
      hoverStrong: "rgba(24, 52, 39, 0.09)",
      primary: "#1d6f5c",
      primaryHover: "#165c4c",
      primaryPressed: "#114b3e",
      primarySoft: "rgba(29, 111, 92, 0.13)",
      primaryBorder: "rgba(29, 111, 92, 0.34)",
      primaryFg: "#f4f9f6",
      teal: "#1b7466",
      text: "#1c2822",
      text2: "#42564c",
      text3: "#64796f",
      success: "#1d765c",
      successSoft: "rgba(29, 118, 92, 0.13)",
      warning: "#a86410",
      warningSoft: "rgba(182, 112, 22, 0.14)",
      error: "#ba3e44",
      errorSoft: "rgba(186, 62, 68, 0.12)",
      info: "#246c94",
      infoSoft: "rgba(36, 108, 148, 0.13)",
      recordHead: "#dce7e0",
      recordBorder: "rgba(24, 52, 39, 0.16)",
      diffBeforeBg: "rgba(186, 62, 68, 0.09)",
      diffAfterBg: "rgba(29, 118, 92, 0.10)",
      shadowMd: "0 6px 20px rgba(24, 52, 39, 0.09)",
      shadowLg: "0 16px 40px rgba(24, 52, 39, 0.14)",
      scrollbar: "rgba(66, 86, 76, 0.26)",
      scrollbarHover: "rgba(66, 86, 76, 0.44)",
      ...LIGHT_BADGES
    }
  },
  {
    id: "mist",
    name: "Nordic Mist",
    tagline: "Северный туман и мягкий сланец",
    isDark: false,
    swatches: ["#e2e7ef", "#edf1f6", "#1e6fa6"],
    tokens: {
      bg: "#e2e7ef",
      railBg: "#d4dce7",
      bgSoft: "#dbe2ec",
      surface: "#edf1f6",
      surface2: "#e1e7f0",
      surface3: "#d4dde9",
      inputBg: "#f3f6fa",
      codeBg: "#d8e0eb",
      border: "rgba(24, 39, 60, 0.11)",
      borderStrong: "rgba(24, 39, 60, 0.21)",
      hover: "rgba(24, 39, 60, 0.045)",
      hoverStrong: "rgba(24, 39, 60, 0.09)",
      primary: "#1e6fa6",
      primaryHover: "#175c8b",
      primaryPressed: "#124c73",
      primarySoft: "rgba(30, 111, 166, 0.13)",
      primaryBorder: "rgba(30, 111, 166, 0.34)",
      primaryFg: "#f5f8fc",
      teal: "#1b747a",
      text: "#1c2430",
      text2: "#465466",
      text3: "#68778a",
      success: "#1b7a62",
      successSoft: "rgba(27, 122, 98, 0.13)",
      warning: "#ab640e",
      warningSoft: "rgba(184, 112, 18, 0.14)",
      error: "#be3d47",
      errorSoft: "rgba(190, 61, 71, 0.12)",
      info: "#1e6fa6",
      infoSoft: "rgba(30, 111, 166, 0.13)",
      recordHead: "#dce3ed",
      recordBorder: "rgba(24, 39, 60, 0.16)",
      diffBeforeBg: "rgba(190, 61, 71, 0.09)",
      diffAfterBg: "rgba(27, 122, 98, 0.10)",
      shadowMd: "0 6px 20px rgba(24, 39, 60, 0.09)",
      shadowLg: "0 16px 40px rgba(24, 39, 60, 0.14)",
      scrollbar: "rgba(70, 84, 102, 0.26)",
      scrollbarHover: "rgba(70, 84, 102, 0.44)",
      ...LIGHT_BADGES
    }
  },
  {
    id: "oat",
    name: "Cashmere Oat",
    tagline: "Тёплый кашемир и пыльный петроль",
    isDark: false,
    swatches: ["#ebe4e1", "#f4efec", "#2d6878"],
    tokens: {
      bg: "#ebe4e1",
      railBg: "#dfd6d2",
      bgSoft: "#e5ddd9",
      surface: "#f4efec",
      surface2: "#e9e1dd",
      surface3: "#ddd3ce",
      inputBg: "#f9f5f3",
      codeBg: "#e2d9d5",
      border: "rgba(54, 34, 30, 0.11)",
      borderStrong: "rgba(54, 34, 30, 0.21)",
      hover: "rgba(54, 34, 30, 0.045)",
      hoverStrong: "rgba(54, 34, 30, 0.09)",
      primary: "#2d6878",
      primaryHover: "#235563",
      primaryPressed: "#1b4550",
      primarySoft: "rgba(45, 104, 120, 0.13)",
      primaryBorder: "rgba(45, 104, 120, 0.34)",
      primaryFg: "#f7f3f1",
      teal: "#296d78",
      text: "#282120",
      text2: "#5a4d4b",
      text3: "#7c6d6a",
      success: "#237660",
      successSoft: "rgba(35, 118, 96, 0.13)",
      warning: "#ab630f",
      warningSoft: "rgba(182, 110, 20, 0.14)",
      error: "#ba3c47",
      errorSoft: "rgba(186, 60, 71, 0.12)",
      info: "#2d6878",
      infoSoft: "rgba(45, 104, 120, 0.13)",
      recordHead: "#e5dcd8",
      recordBorder: "rgba(54, 34, 30, 0.16)",
      diffBeforeBg: "rgba(186, 60, 71, 0.09)",
      diffAfterBg: "rgba(35, 118, 96, 0.10)",
      shadowMd: "0 6px 20px rgba(54, 34, 30, 0.09)",
      shadowLg: "0 16px 40px rgba(54, 34, 30, 0.14)",
      scrollbar: "rgba(90, 77, 75, 0.26)",
      scrollbarHover: "rgba(90, 77, 75, 0.44)",
      ...LIGHT_BADGES
    }
  },
  {
    id: "dark",
    name: "Studio Dark",
    tagline: "Тёмный сланец и небесный акцент",
    isDark: true,
    swatches: ["#0b1017", "#131b26", "#38bdf8"],
    tokens: {
      bg: "#0b1017",
      railBg: "#0f151f",
      bgSoft: "#0e141d",
      surface: "#131b26",
      surface2: "#192332",
      surface3: "#212e42",
      inputBg: "#0f1620",
      codeBg: "#0a0f16",
      border: "rgba(186, 214, 247, 0.10)",
      borderStrong: "rgba(186, 214, 247, 0.20)",
      hover: "rgba(186, 214, 247, 0.05)",
      hoverStrong: "rgba(186, 214, 247, 0.10)",
      primary: "#38bdf8",
      primaryHover: "#5ccbff",
      primaryPressed: "#22a5e0",
      primarySoft: "rgba(56, 189, 248, 0.15)",
      primaryBorder: "rgba(56, 189, 248, 0.36)",
      primaryFg: "#071622",
      teal: "#5eead4",
      text: "rgba(241, 245, 249, 0.93)",
      text2: "rgba(203, 213, 225, 0.78)",
      text3: "rgba(148, 163, 184, 0.64)",
      success: "#4ade9e",
      successSoft: "rgba(74, 222, 158, 0.15)",
      warning: "#f2c97d",
      warningSoft: "rgba(242, 201, 125, 0.16)",
      error: "#f07d7d",
      errorSoft: "rgba(240, 125, 125, 0.15)",
      info: "#38bdf8",
      infoSoft: "rgba(56, 189, 248, 0.15)",
      recordHead: "#1b2535",
      recordBorder: "#2b394f",
      diffBeforeBg: "rgba(240, 125, 125, 0.12)",
      diffAfterBg: "rgba(74, 222, 158, 0.12)",
      shadowMd: "0 8px 24px rgba(0, 0, 0, 0.38)",
      shadowLg: "0 18px 48px rgba(0, 0, 0, 0.50)",
      scrollbar: "rgba(148, 163, 184, 0.30)",
      scrollbarHover: "rgba(148, 163, 184, 0.50)",
      ...DARK_BADGES
    }
  }
];

const THEME_MAP = new Map<ThemeId, ThemePreset>(THEMES.map((preset) => [preset.id, preset]));

export function isThemeId(value: string): value is ThemeId {
  return THEME_MAP.has(value as ThemeId);
}

export function getThemePreset(id: ThemeId): ThemePreset {
  return THEME_MAP.get(id) ?? THEMES[0]!;
}

export function getNaiveTheme(id: ThemeId): GlobalTheme | null {
  return getThemePreset(id).isDark ? darkTheme : null;
}

const FONT_FAMILY =
  'Inter, system-ui, -apple-system, "Segoe UI", Roboto, Helvetica, Arial, sans-serif';
const FONT_FAMILY_MONO =
  'ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace';

export function getThemeOverrides(id: ThemeId): GlobalThemeOverrides {
  const preset = getThemePreset(id);
  const t = preset.tokens;

  return {
    common: {
      borderRadius: "9px",
      borderRadiusSmall: "6px",
      fontFamily: FONT_FAMILY,
      fontFamilyMono: FONT_FAMILY_MONO,
      fontSize: "14px",
      bodyColor: t.bg,
      cardColor: t.surface,
      modalColor: t.surface,
      popoverColor: t.surface,
      tableColor: t.surface,
      tableColorHover: t.hover,
      tableColorStriped: t.surface2,
      tableHeaderColor: t.surface2,
      inputColor: t.inputBg,
      inputColorDisabled: t.surface2,
      actionColor: t.surface2,
      hoverColor: t.hover,
      pressedColor: t.hoverStrong,
      borderColor: t.border,
      dividerColor: t.border,
      tagColor: t.surface2,
      avatarColor: t.surface3,
      codeColor: t.codeBg,
      textColorBase: t.text,
      textColor1: t.text,
      textColor2: t.text2,
      textColor3: t.text3,
      placeholderColor: t.text3,
      primaryColor: t.primary,
      primaryColorHover: t.primaryHover,
      primaryColorPressed: t.primaryPressed,
      primaryColorSuppl: t.primaryHover,
      successColor: t.success,
      successColorHover: t.success,
      successColorPressed: t.success,
      warningColor: t.warning,
      warningColorHover: t.warning,
      warningColorPressed: t.warning,
      errorColor: t.error,
      errorColorHover: t.error,
      errorColorPressed: t.error,
      infoColor: t.info,
      infoColorHover: t.info,
      infoColorPressed: t.info
    },
    Layout: {
      color: t.bg,
      siderColor: t.bgSoft,
      headerColor: t.bgSoft
    },
    Card: {
      color: t.surface,
      colorEmbedded: t.surface2,
      borderColor: t.border,
      titleFontWeight: "600",
      paddingMedium: "18px 20px"
    },
    Drawer: {
      color: t.surface,
      headerBorderBottom: `1px solid ${t.border}`,
      footerBorderTop: `1px solid ${t.border}`
    },
    Modal: {
      color: t.surface
    },
    DataTable: {
      tdColor: t.surface,
      tdColorHover: t.hover,
      thColor: t.surface2,
      thTextColor: t.text2,
      borderColor: t.border
    },
    Tabs: {
      tabFontWeightActive: "600",
      colorSegment: t.surface2,
      tabColorSegment: t.surface
    },
    Button: {
      textColorPrimary: t.primaryFg,
      textColorHoverPrimary: t.primaryFg,
      textColorPressedPrimary: t.primaryFg,
      textColorFocusPrimary: t.primaryFg
    },
    Input: {
      color: t.inputBg,
      colorFocus: t.inputBg,
      border: `1px solid ${t.border}`,
      borderHover: `1px solid ${t.borderStrong}`
    },
    Select: {
      peers: {
        InternalSelection: {
          color: t.inputBg,
          colorActive: t.inputBg,
          border: `1px solid ${t.border}`,
          borderHover: `1px solid ${t.borderStrong}`
        },
        InternalSelectMenu: {
          color: t.surface,
          optionColorPending: t.hover,
          optionColorActive: t.primarySoft,
          optionColorActivePending: t.primarySoft
        }
      }
    },
    Dropdown: {
      color: t.surface,
      optionColorHover: t.hover
    },
    Popover: {
      color: t.surface
    },
    Alert: {
      colorInfo: t.infoSoft,
      colorWarning: t.warningSoft,
      colorError: t.errorSoft,
      colorSuccess: t.successSoft
    }
  };
}

export function applyThemeToDom(id: ThemeId): void {
  const preset = getThemePreset(id);
  const t = preset.tokens;
  const root = document.documentElement;

  root.dataset.theme = preset.id;
  root.dataset.scheme = preset.isDark ? "dark" : "light";
  root.classList.toggle("dark", preset.isDark);
  root.style.colorScheme = preset.isDark ? "dark" : "light";

  const meta = document.querySelector('meta[name="color-scheme"]');
  if (meta) {
    meta.setAttribute("content", preset.isDark ? "dark" : "light");
  }

  const vars: Record<string, string> = {
    "--c-bg": t.bg,
    "--c-rail-bg": t.railBg,
    "--c-bg-soft": t.bgSoft,
    "--c-surface": t.surface,
    "--c-surface-2": t.surface2,
    "--c-surface-3": t.surface3,
    "--c-input-bg": t.inputBg,
    "--c-code-bg": t.codeBg,
    "--c-border": t.border,
    "--c-border-strong": t.borderStrong,
    "--c-hover": t.hover,
    "--c-hover-strong": t.hoverStrong,
    "--c-primary": t.primary,
    "--c-primary-hover": t.primaryHover,
    "--c-primary-pressed": t.primaryPressed,
    "--c-primary-soft": t.primarySoft,
    "--c-primary-border": t.primaryBorder,
    "--c-primary-fg": t.primaryFg,
    "--c-teal": t.teal,
    "--c-text": t.text,
    "--c-text-2": t.text2,
    "--c-text-3": t.text3,
    "--c-success": t.success,
    "--c-success-soft": t.successSoft,
    "--c-warning": t.warning,
    "--c-warning-soft": t.warningSoft,
    "--c-error": t.error,
    "--c-error-soft": t.errorSoft,
    "--c-info": t.info,
    "--c-info-soft": t.infoSoft,
    "--c-record-head": t.recordHead,
    "--c-record-border": t.recordBorder,
    "--c-diff-before-bg": t.diffBeforeBg,
    "--c-diff-after-bg": t.diffAfterBg,
    "--shadow-md": t.shadowMd,
    "--shadow-lg": t.shadowLg,
    "--c-scrollbar": t.scrollbar,
    "--c-scrollbar-hover": t.scrollbarHover,
    "--c-badge-get-bg": t.badgeGetBg,
    "--c-badge-get-fg": t.badgeGetFg,
    "--c-badge-post-bg": t.badgePostBg,
    "--c-badge-post-fg": t.badgePostFg,
    "--c-badge-put-bg": t.badgePutBg,
    "--c-badge-put-fg": t.badgePutFg,
    "--c-badge-patch-bg": t.badgePatchBg,
    "--c-badge-patch-fg": t.badgePatchFg,
    "--c-badge-delete-bg": t.badgeDeleteBg,
    "--c-badge-delete-fg": t.badgeDeleteFg,
    "--c-badge-grpc-bg": t.badgeGrpcBg,
    "--c-badge-grpc-fg": t.badgeGrpcFg
  };

  for (const [key, value] of Object.entries(vars)) {
    root.style.setProperty(key, value);
  }
}
