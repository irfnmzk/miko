import { CameraView } from "expo-camera";
import { QrCode } from "lucide-react-native";
import { Pressable, StyleSheet, View } from "react-native";
import Svg, { Defs, RadialGradient, Rect, Stop } from "react-native-svg";

import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useDark } from "@/ui/use-dark";

const cardHeight = 250;
const reticleSize = 150;
const reticleTop = 36;
const reticleRadius = 28;

interface ScanCardProps {
  cameraActive: boolean;
  hint: string;
  onScanPress: () => void;
  onScan: (data: string) => void;
}

export function ScanCard(props: ScanCardProps) {
  const dark = useDark();
  const inkClass = dark ? "text-white/80" : "text-black/70";
  return (
    <Pressable
      accessibilityRole={props.cameraActive ? undefined : "button"}
      accessibilityLabel={props.cameraActive ? undefined : "Scan QR code"}
      disabled={props.cameraActive}
      onPress={props.onScanPress}
      className={cn("overflow-hidden rounded-[26px]", dark ? "bg-black" : "bg-white")}
      style={{ height: cardHeight }}
    >
      <Svg accessibilityElementsHidden height="100%" width="100%" style={StyleSheet.absoluteFill}>
        <Defs>
          <RadialGradient id="scan-backdrop" cx="50%" cy="50%" r="50%">
            <Stop offset="0%" stopColor={dark ? "#2e2e2e" : "#f4f4f5"} />
            <Stop offset="100%" stopColor={dark ? "#0e0e0e" : "#d9d9dc"} />
          </RadialGradient>
        </Defs>
        <Rect fill="url(#scan-backdrop)" height="100%" width="100%" />
      </Svg>
      {props.cameraActive ? (
        <CameraView
          active
          facing="back"
          barcodeScannerSettings={{ barcodeTypes: ["qr"] }}
          onBarcodeScanned={(result) => props.onScan(result.data)}
          style={StyleSheet.absoluteFill}
        />
      ) : null}
      <View
        pointerEvents="none"
        className="absolute inset-x-0 items-center gap-3.5 px-6"
        style={{ top: reticleTop }}
      >
        <View
          className={cn(
            "items-center justify-center gap-2 border-[3px]",
            dark ? "border-white/80" : "border-black/70",
          )}
          style={{ borderRadius: reticleRadius, height: reticleSize, width: reticleSize }}
        >
          {props.cameraActive ? null : (
            <>
              <QrCode size={44} strokeWidth={1.5} color={dark ? "#ffffffb3" : "#00000099"} />
              <AppText className={cn("text-sm font-medium", inkClass)}>Tap to scan</AppText>
            </>
          )}
        </View>
        <AppText className={cn("text-center text-sm", inkClass)}>{props.hint}</AppText>
      </View>
    </Pressable>
  );
}
