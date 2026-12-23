import { AppText } from "@/ui/app-text";

export function ErrorLine(props: { message: string }) {
  if (props.message === "") return null;
  return (
    <AppText accessibilityRole="alert" className="text-sm text-error-foreground">
      {props.message}
    </AppText>
  );
}
