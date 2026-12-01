<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(defineProps<{ method: string; grpc?: boolean }>(), { grpc: false });

const label = computed(() => (props.grpc ? "gRPC" : (props.method || "").toUpperCase() || "—"));

const kind = computed(() => {
  if (props.grpc) return "grpc";
  const method = (props.method || "").trim().toUpperCase();
  switch (method) {
    case "GET":
      return "get";
    case "POST":
      return "post";
    case "PUT":
      return "put";
    case "PATCH":
      return "patch";
    case "DELETE":
      return "delete";
    default:
      return "default";
  }
});
</script>

<template>
  <span class="method-badge mono" :class="`method-badge--${kind}`">{{ label }}</span>
</template>

<style scoped>
.method-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 52px;
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.03em;
  line-height: 1.5;
}

.method-badge--get {
  background: var(--c-badge-get-bg);
  color: var(--c-badge-get-fg);
}

.method-badge--post {
  background: var(--c-badge-post-bg);
  color: var(--c-badge-post-fg);
}

.method-badge--put {
  background: var(--c-badge-put-bg);
  color: var(--c-badge-put-fg);
}

.method-badge--patch {
  background: var(--c-badge-patch-bg);
  color: var(--c-badge-patch-fg);
}

.method-badge--delete {
  background: var(--c-badge-delete-bg);
  color: var(--c-badge-delete-fg);
}

.method-badge--grpc {
  background: var(--c-badge-grpc-bg);
  color: var(--c-badge-grpc-fg);
}

.method-badge--default {
  background: var(--c-hover-strong);
  color: var(--c-text-2);
}
</style>
