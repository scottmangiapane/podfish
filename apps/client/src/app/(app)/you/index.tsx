import { useMutation } from "@tanstack/react-query";
import { Platform, Pressable, View } from "react-native";

import { signOut } from "@/api/auth";
import Button from "@/components/Button";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsLink, SettingsSection } from "@/components/Settings";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { downloads } from "@/player/downloads";
import { session } from "@/session";
import { setAppearance, useAppearance, useColors, type TAppearance } from "@/theme";

// Only the server can remove the web app's cookie, so it can't sign out without it.
const canForceSignOut = Platform.OS !== "web";

const APPEARANCES: { label: string; value: TAppearance }[] = [
  { label: "System", value: "system" },
  { label: "Light", value: "light" },
  { label: "Dark", value: "dark" },
];

export default function You() {
  const appearance = useAppearance();
  const colors = useColors();
  const user = session.use((state) => state.user);
  const mutation = useMutation({ mutationFn: signOut });

  return (
    <Page title={user?.username ?? "You"}>
      <View style={{ gap: 8 }}>
        <Text color="dim" role="heading" weight="semibold">Appearance</Text>
        <View role="radiogroup" style={{ backgroundColor: colors.card, borderRadius: 14, flexDirection: "row", gap: 2, padding: 4 }}>
          {APPEARANCES.map(({ label, value }) => {
            const selected = value === appearance;
            return (
              <Pressable
                accessibilityLabel={label}
                aria-checked={selected}
                key={value}
                onPress={() => setAppearance(value)}
                role="radio"
                style={{
                  alignItems: "center",
                  backgroundColor: selected ? colors.accent : undefined,
                  borderRadius: 10,
                  flex: 1,
                  justifyContent: "center",
                  minHeight: 44,
                }}
              >
                <Text color={selected ? "onAccent" : "text"} weight="semibold">{label}</Text>
              </Pressable>
            );
          })}
        </View>
      </View>
      {downloads.isSupported && (
        <SettingsSection title="Listening">
          <SettingsLink href="/you/downloads" label="Downloads" />
        </SettingsSection>
      )}
      <SettingsSection title="Account">
        <SettingsLink href="/you/account" label="Change password" />
        <SettingsLink href="/you/devices" label="Signed-in devices" />
        <SettingsLink href="/you/import-export" label="Import and export" />
      </SettingsSection>
      {user?.is_admin && (
        <SettingsSection title="Admin">
          <SettingsLink href="/you/people" label="People and invites" />
        </SettingsSection>
      )}
      <Message error={mutation.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Sign out" loading={mutation.isPending} onPress={() => mutation.mutate(false)} variant="secondary" />
      </View>
      {canForceSignOut && mutation.error && (
        <Sheet onClose={mutation.reset} title="The server didn't sign you out">
          <Text color="dim" style={{ paddingBottom: 8, paddingHorizontal: 20 }}>
            You can still sign out on this device. Listening that hasn&apos;t synced yet will be lost, and the server will
            keep this device in its list until you remove it or it expires.
          </Text>
          <SheetItem color="danger" icon="logout" label="Sign out anyway" onPress={() => mutation.mutate(true)} />
          <SheetItem icon="close" label="Cancel" onPress={mutation.reset} />
        </Sheet>
      )}
    </Page>
  );
}
