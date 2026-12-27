import { View } from "react-native";

import { AppText } from "@/ui/app-text";

export function JobDescriptionRow(props: { job: string }) {
  const description = props.job || "Not set yet.";
  return (
    <View accessibilityLabel={`Job description, ${description}`} className="gap-1 px-4 py-3">
      <AppText className="text-heading">Job description</AppText>
      <AppText selectable className="text-sm text-muted-foreground">
        {description}
      </AppText>
    </View>
  );
}
