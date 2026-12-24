import { useDevices, useSignOutDevice } from "@/api/queries";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import { formatDate } from "@/format";

export default function Devices() {
  const { data: devices, error } = useDevices();
  const signOutDevice = useSignOutDevice();
  return (
    <Page backTo="/you" title="Signed-in devices">
      <Message error={error ?? signOutDevice.error} />
      {devices && (
        <SettingsSection title="Devices">
          {devices.map((device) => {
            const name = device.device_name || "Unknown device";
            return (
              <SettingsRow detail={`Last used: ${formatDate(device.last_used_at)}`} key={device.session_id} label={name}>
                <IconButton
                  color="danger"
                  icon="logout"
                  label={`Sign out ${name}`}
                  onPress={() => signOutDevice.mutate(device.session_id)}
                />
              </SettingsRow>
            );
          })}
        </SettingsSection>
      )}
    </Page>
  );
}
