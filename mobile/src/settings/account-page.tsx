import { ScrollView } from "react-native";

import type { HarnessCatalog } from "~/api/types";
import { spendText } from "~/features/members/limits-text";

import { getMe, listHarnesses } from "@/api/endpoints";
import { accountResetText } from "@/settings/timestamp-text";
import { renameMe } from "@/settings/workspace-settings-api";
import { useSettingsAction } from "@/settings/use-settings-action";
import { useSettingsRequest } from "@/settings/use-settings-request";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { TextFieldRow } from "@/ui/text-field-row";
import { useConnection } from "@/workspaces/server-context";

function Loading(props: { loading: boolean; error: string }) {
  if (props.loading)
    return <EmptyState title="Reading your account" detail="Loading this workspace setting." />;
  if (props.error) return <EmptyState title="Couldn't load settings" detail={props.error} />;
  return null;
}

export function AccountPage() {
  const connection = useConnection();
  const account = useSettingsRequest(() => getMe(connection), null);
  const harnesses = useSettingsRequest(() => listHarnesses(connection), [] as HarnessCatalog[]);
  const action = useSettingsAction();
  const me = account.value;
  if (me === null) return <Loading loading={account.loading} error={account.error} />;
  const usage = me.usage;
  const limits = me.limits;
  const footer = [
    accountResetText(limits.spendResets),
    harnesses.loading ? "Reading harness usage." : "",
  ]
    .filter(Boolean)
    .join(" ");
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ListSection title="Account" footer={action.error || undefined}>
        <TextFieldRow
          key={me.name}
          label="Your name"
          value={me.name}
          required
          maxLength={60}
          onSave={(name) =>
            void action.run(
              async () => account.setValue(await renameMe(connection, name)),
              "Couldn't rename you.",
            )
          }
        />
      </ListSection>
      <ErrorLine message={harnesses.error} />
      <ListSection title="This month" footer={footer || undefined}>
        {harnesses.value.map((harness) => (
          <ListRow
            key={harness.id}
            label={harness.name}
            value={spendText(harness, usage, limits)}
          />
        ))}
        <ListRow label="Bots" value={`${usage.bots} of ${limits.bots}`} />
        <ListRow label="Computers" value={`${usage.computers} of ${limits.computers}`} />
        <ListRow label="CPU" value={`${usage.cpus} of ${limits.cpus}`} />
        <ListRow
          label="Memory"
          value={`${Math.round(usage.memoryMb / 1024)} of ${Math.round(limits.memoryMb / 1024)} GB`}
        />
        <ListRow
          label="Storage"
          value={`${Math.round(usage.storageBytes / 1024 / 1024 / 1024)} of ${Math.round(limits.storageMb / 1024)} GB`}
        />
      </ListSection>
    </ScrollView>
  );
}
