import { h } from "vue";
import { NButton, useMessage, useNotification } from "naive-ui";
import { useAuthStore } from "@/stores/auth";
import { useSnapshotStore } from "@/stores/snapshot";
import { apiErrorMessage } from "@/api/http";

// Marks the snapshot dirty and offers a one-click Deploy action right in the feedback toast.
export function useDeployPrompt() {
  const message = useMessage();
  const notification = useNotification();
  const authStore = useAuthStore();
  const snapshotStore = useSnapshotStore();

  function notifySaved(text: string): void {
    snapshotStore.markPendingChanges();

    if (!authStore.canDeploy) {
      message.success(text);
      return;
    }

    const handle = notification.success({
      title: text,
      content: "Deploy the snapshot to push this change to connected gateways.",
      duration: 6000,
      action: () =>
        h(
          NButton,
          {
            size: "small",
            type: "primary",
            secondary: true,
            loading: snapshotStore.deploying,
            onClick: async () => {
              if (snapshotStore.deploying) return;
              try {
                await snapshotStore.deploy();
                handle.destroy();
                message.success("Snapshot deployed to gateways");
              } catch (error) {
                message.error(apiErrorMessage(error, "Unable to deploy snapshot"));
              }
            }
          },
          { default: () => "Deploy now" }
        )
    });
  }

  return { notifySaved };
}
