import { useState } from "react";

import { useDevices, useSignOutDevice } from "@/api/queries";
import type { TDevice } from "@/api/types";
import ConfirmSheet from "@/components/ConfirmSheet";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import { formatDate } from "@/format";

export default function Devices() {
  const query = useDevices();
  const signOutDevice = useSignOutDevice();
  const [chosen, setChosen] = useState<TDevice | null>(null);
  const current = query.data?.filter((device) => device.is_current) ?? [];
  const others = query.data?.filter((device) => !device.is_current) ?? [];

  function confirm(device: TDevice) {
    setChosen(null);
    signOutDevice.mutate(device.session_id);
  }

  return (
    <Page backTo="/you" title="Signed-in devices">
      <Message error={signOutDevice.error} />
      {!query.data && <LoadStatus query={query} />}
      {current.length > 0 && (
        <SettingsSection title="This device">
          {current.map((device) => <SettingsRow key={device.session_id} label={getName(device)} />)}
        </SettingsSection>
      )}
      {others.length > 0 && (
        <SettingsSection title="Other devices">
          {others.map((device) => (
            <SettingsRow detail={`Last used: ${formatDate(device.last_used_at)}`} key={device.session_id} label={getName(device)}>
              <IconButton color="danger" icon="logout" label={`Sign out ${getName(device)}`} onPress={() => setChosen(device)} />
            </SettingsRow>
          ))}
        </SettingsSection>
      )}
      {chosen && (
        <ConfirmSheet
          icon="logout"
          label="Sign out"
          message={`Last used: ${formatDate(chosen.last_used_at)}`}
          onCancel={() => setChosen(null)}
          onConfirm={() => confirm(chosen)}
          title={`Sign out ${getName(chosen)}?`}
        />
      )}
    </Page>
  );
}

function getName(device: TDevice) {
  return device.device_name || "Unknown device";
}
