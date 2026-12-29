import { useMutation } from "@tanstack/react-query";
import { Platform, View } from "react-native";

import { signOut } from "@/api/auth";
import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsLink, SettingsRow, SettingsSection } from "@/components/Settings";
import Text from "@/components/Text";
import Toggle from "@/components/Toggle";
import Touchable from "@/components/Touchable";
import { autoplay } from "@/player/autoplay";
import { downloads } from "@/player/downloads";
import { session } from "@/session";
import { RADIUS, setAppearance, useAppearance, useColors, type TAppearance } from "@/theme";

// Only the server can remove the web app's cookie, so it can't sign out without it.
const canForceSignOut = Platform.OS !== "web";

const APPEARANCES: { label: string; value: TAppearance }[] = [
  { label: "System", value: "system" },
  { label: "Light", value: "light" },
  { label: "Dark", value: "dark" },
];

export default function You() {
  const appearance = useAppearance();
  const autoplays = autoplay.use(({ enabled }) => enabled);
  const colors = useColors();
  const user = session.use((state) => state.user);
  const mutation = useMutation({ mutationFn: signOut });

  return (
    <Page title={user?.username ?? "You"}>
      <SettingsSection title="Appearance">
        <View role="radiogroup" style={{ flexDirection: "row", gap: 4, padding: 4 }}>
          {APPEARANCES.map(({ label, value }) => {
            const selected = value === appearance;
            return (
              <Touchable
                accessibilityLabel={label}
                aria-checked={selected}
                key={value}
                onPress={() => setAppearance(value)}
                role="radio"
                style={{
                  alignItems: "center",
                  backgroundColor: selected ? colors.selected : undefined,
                  borderRadius: RADIUS.small,
                  flex: 1,
                  justifyContent: "center",
                  minHeight: 44,
                }}
              >
                <Text color={selected ? "accent" : "text"} weight="semibold">{label}</Text>
              </Touchable>
            );
          })}
        </View>
      </SettingsSection>
      <SettingsSection title="Listening">
        <SettingsRow detail="When Up Next is empty, keep playing the same podcast" label="Autoplay">
          <Toggle label="Autoplay" onChange={autoplay.setEnabled} value={autoplays} />
        </SettingsRow>
        {downloads.isSupported && <SettingsLink href="/you/downloads" label="Downloads" />}
      </SettingsSection>
      <SettingsSection title="Account">
        <SettingsLink href="/you/account" label="Change password" />
        <SettingsLink href="/you/devices" label="Signed-in devices" />
        <SettingsLink href="/you/import-export" label="Import and export" />
      </SettingsSection>
      {user?.is_admin && (
        <SettingsSection title="Admin">
          <SettingsLink href="/you/people" label="People and invites" />
          <SettingsLink href="/you/storage" label="Storage" />
        </SettingsSection>
      )}
      <Message error={mutation.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Sign out" loading={mutation.isPending} onPress={() => mutation.mutate(false)} variant="secondary" />
      </View>
      {canForceSignOut && mutation.error && (
        <ConfirmSheet
          icon="logout"
          label="Sign out anyway"
          message="You can still sign out on this device. Listening that hasn't synced yet will be lost, and the server will keep this device in its list until you remove it or it expires."
          onCancel={mutation.reset}
          onConfirm={() => mutation.mutate(true)}
          title="The server didn't sign you out"
        />
      )}
    </Page>
  );
}
