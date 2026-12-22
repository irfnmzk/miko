import { aboutLines } from "~/features/settings/about-lines";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { UpdateRow } from "~/features/settings/update-row";
import { useAbout } from "~/features/settings/use-about";
import { useDeviceStore } from "~/state/device-store";

function AboutRow({ label, value }: { label: string; value: string }) {
  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3 text-sm">
      <span className="text-foreground">{label}</span>
      <span className="font-mono text-xs text-muted-foreground">{value}</span>
    </li>
  );
}

export function AboutPage() {
  const about = useAbout();
  const device = useDeviceStore((state) => state.device);
  return (
    <SettingsSection title="About">
      <SettingsGroup label="About miko">
        {aboutLines(about, device).map((line) =>
          line.kind === "update" ? (
            <UpdateRow key="update" update={line.update} />
          ) : (
            <AboutRow key={line.label} label={line.label} value={line.value} />
          ),
        )}
      </SettingsGroup>
    </SettingsSection>
  );
}
