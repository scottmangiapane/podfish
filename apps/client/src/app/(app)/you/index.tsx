import { useMutation } from "@tanstack/react-query";
import { Pressable, View } from "react-native";

import { signOut } from "@/api/auth";
import Button from "@/components/Button";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsLink, SettingsSection } from "@/components/Settings";
import Text from "@/components/Text";
import { session } from "@/session";
import { setAppearance, useAppearance, useColors, type TAppearance } from "@/theme";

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
      <SettingsSection title="Account">
        <SettingsLink href="/you/account" label="Password and email" />
        <SettingsLink href="/you/devices" label="Signed-in devices" />
        <SettingsLink href="/add" label="Import podcasts" />
      </SettingsSection>
      {user?.is_admin && (
        <SettingsSection title="Admin">
          <SettingsLink href="/you/people" label="People and invites" />
        </SettingsSection>
      )}
      <Message error={mutation.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Sign out" loading={mutation.isPending} onPress={() => mutation.mutate()} variant="secondary" />
      </View>
    </Page>
  );
}
