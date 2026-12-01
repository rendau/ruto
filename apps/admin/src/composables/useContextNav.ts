import { reactive, ref } from "vue";
import type { EndpointMain } from "@/api/types";

export type RootSectionId =
  | "general"
  | "cors"
  | "jwt"
  | "auth"
  | "logging"
  | "compression"
  | "ratelimit"
  | "trusted"
  | "variables";

export interface RootSectionMeta {
  id: RootSectionId;
  label: string;
  shortDesc: string;
}

export const ROOT_SECTIONS: readonly RootSectionMeta[] = [
  { id: "general", label: "General", shortDesc: "Base URL, workers, own errors" },
  { id: "cors", label: "CORS & Seen Origins", shortDesc: "Origins, methods, headers" },
  { id: "jwt", label: "JWT Providers", shortDesc: "OIDC discovery & JWKS keys" },
  { id: "auth", label: "Authentication", shortDesc: "Default auth methods" },
  { id: "logging", label: "Logging", shortDesc: "Default request/response logs" },
  { id: "compression", label: "Compression", shortDesc: "Backend & client encoding" },
  { id: "ratelimit", label: "Rate Limit", shortDesc: "Global gateway quotas" },
  { id: "trusted", label: "Trusted Clients", shortDesc: "IPs exempt from blocks & limits" },
  { id: "variables", label: "Variables", shortDesc: "Global {{var}} defaults" }
];

export type SecuritySectionId = "overview" | "blocks" | "trusted";
export type AccessSectionId = "users" | "api-keys" | "oauth";

// Shared contextual navigation state linking domain views with the Studio Dual-Rail sub-panel.
const rootSection = ref<RootSectionId>("general");
const rootShowAll = ref(false);
const rootDirtySections = ref<Set<RootSectionId>>(new Set());
const rootSummaries = reactive<Record<RootSectionId, string>>({
  general: "",
  cors: "",
  jwt: "",
  auth: "",
  logging: "",
  compression: "",
  ratelimit: "",
  trusted: "",
  variables: ""
});

const securitySection = ref<SecuritySectionId>("overview");
const securityStats = reactive({
  activeBlocks: 0,
  agentBlocks: 0,
  trustedCount: 0
});

const accessSection = ref<AccessSectionId>("users");

// Cache of endpoints visited per app so Command Palette (⌘K) can jump directly to endpoints.
const endpointsByApp = reactive<Record<string, EndpointMain[]>>({});

export function useContextNav() {
  function setRootSection(id: RootSectionId): void {
    rootSection.value = id;
  }

  function setRootDirtySections(ids: RootSectionId[]): void {
    rootDirtySections.value = new Set(ids);
  }

  function setRootSummary(id: RootSectionId, text: string): void {
    rootSummaries[id] = text;
  }

  function setSecuritySection(id: SecuritySectionId): void {
    securitySection.value = id;
  }

  function setAccessSection(id: AccessSectionId): void {
    accessSection.value = id;
  }

  function cacheAppEndpoints(appId: string, list: EndpointMain[]): void {
    if (!appId) return;
    endpointsByApp[appId] = list;
  }

  return {
    rootSection,
    rootShowAll,
    rootDirtySections,
    rootSummaries,
    securitySection,
    securityStats,
    accessSection,
    endpointsByApp,
    setRootSection,
    setRootDirtySections,
    setRootSummary,
    setSecuritySection,
    setAccessSection,
    cacheAppEndpoints
  };
}
