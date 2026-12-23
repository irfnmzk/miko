import { AlertDialog, Button, Host, OutlinedButton, Text } from "@expo/ui/jetpack-compose";

import { closeDialog, type ConfirmRequest, useDialogStore } from "@/ui/dialog-store";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

export function confirm(request: ConfirmRequest): void {
  useDialogStore.setState({ request });
}

function ConfirmDialog(props: { request: ConfirmRequest }) {
  const { request } = props;
  const dark = useDark();
  const card = useTokenColor("bg-grouped-card");
  const foreground = useTokenColor("text-foreground");
  const muted = useTokenColor("text-muted-foreground");
  const primary = useTokenColor(request.destructive ? "bg-error" : "bg-primary");
  const onPrimary = useTokenColor("text-primary-foreground");
  return (
    <Host
      colorScheme={dark ? "dark" : "light"}
      ignoreSafeAreaKeyboardInsets
      style={{ width: 0, height: 0 }}
    >
      <AlertDialog
        onDismissRequest={closeDialog}
        tonalElevation={0}
        colors={{ containerColor: card, titleContentColor: foreground, textContentColor: muted }}
      >
        <AlertDialog.Title>
          <Text style={{ fontFamily: "Inter", fontSize: 20 }}>{request.title}</Text>
        </AlertDialog.Title>
        {request.message ? (
          <AlertDialog.Text>
            <Text style={{ fontFamily: "Inter", fontSize: 14 }}>{request.message}</Text>
          </AlertDialog.Text>
        ) : null}
        <AlertDialog.DismissButton>
          <OutlinedButton onClick={closeDialog} colors={{ contentColor: foreground }}>
            <Text style={{ fontFamily: "Inter", fontSize: 14 }}>Cancel</Text>
          </OutlinedButton>
        </AlertDialog.DismissButton>
        <AlertDialog.ConfirmButton>
          <Button
            onClick={() => {
              closeDialog();
              request.onConfirm();
            }}
            colors={{ containerColor: primary, contentColor: onPrimary }}
          >
            <Text style={{ fontFamily: "Inter", fontSize: 14 }}>{request.confirmText}</Text>
          </Button>
        </AlertDialog.ConfirmButton>
      </AlertDialog>
    </Host>
  );
}

export function DialogHost() {
  const request = useDialogStore((state) => state.request);
  return request === null ? null : <ConfirmDialog request={request} />;
}
