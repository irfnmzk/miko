import { useState } from "react";
import { TextInput, View } from "react-native";

import { AppText } from "@/ui/app-text";
import { useTokenColor } from "@/ui/use-token-color";

export function TextFieldRow(props: {
  label: string;
  value: string;
  placeholder?: string;
  maxLength?: number;
  required?: boolean;
  onSave: (value: string) => void;
}) {
  const [draft, setDraft] = useState(props.value);
  const placeholder = useTokenColor("text-muted-foreground");

  function save() {
    const next = draft.trim();
    if (next === "" && props.required) {
      setDraft(props.value);
      return;
    }
    setDraft(next);
    if (next === props.value) return;
    props.onSave(next);
  }

  return (
    <View className="min-h-18 justify-center gap-1 px-4 py-3">
      <AppText className="text-sm text-muted-foreground">{props.label}</AppText>
      <TextInput
        value={draft}
        onChangeText={setDraft}
        onEndEditing={save}
        placeholder={props.placeholder}
        placeholderTextColor={placeholder}
        maxLength={props.maxLength}
        returnKeyType="done"
        accessibilityLabel={props.label}
        className="py-1 font-sans text-heading text-foreground"
      />
    </View>
  );
}
