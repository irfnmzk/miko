import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useState } from "react";
import { ScrollView, TextInput, View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";

import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";
import { ScanCard } from "@/workspaces/scan-card";
import { useAddWorkspace } from "@/workspaces/use-add-workspace";
import { useQrScanner } from "@/workspaces/use-qr-scanner";

type Navigation = NativeStackNavigationProp<Routes, "AddWorkspace">;

export function AddWorkspaceScreen() {
  const navigation = useNavigation<Navigation>();
  const [link, setLink] = useState("");
  const placeholder = useTokenColor("text-muted-foreground");
  const adding = useAddWorkspace(() => navigation.popTo("Home"));
  const scanner = useQrScanner(adding.add);

  return (
    <ScreenFrame title="Add workspace" onBack={() => navigation.goBack()}>
      <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
        <ScrollView
          contentContainerClassName="gap-6 px-4 pt-6 pb-10"
          keyboardShouldPersistTaps="handled"
        >
          <ScanCard
            cameraActive={scanner.cameraActive}
            hint="On your desktop, open Settings → Devices, turn on Phone access and tap Pair a phone."
            onScanPress={() => void scanner.start()}
            onScan={scanner.scan}
          />
          <View className="gap-3">
            <AppText className="px-1 text-label font-medium text-muted-foreground">
              Or paste a pairing link
            </AppText>
            <View className="flex-row gap-2">
              <TextInput
                value={link}
                onChangeText={setLink}
                placeholder="miko://pair…"
                placeholderTextColor={placeholder}
                autoCapitalize="none"
                autoCorrect={false}
                keyboardType="url"
                className="min-h-12 flex-1 rounded-full bg-grouped-card px-4 font-sans text-sm text-foreground"
              />
              <Button label="Add" busy={adding.busy} onPress={() => void adding.add(link)} />
            </View>
            {adding.status ? (
              <AppText className="text-sm text-muted-foreground">{adding.status}</AppText>
            ) : null}
            <ErrorLine message={adding.error} />
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </ScreenFrame>
  );
}
