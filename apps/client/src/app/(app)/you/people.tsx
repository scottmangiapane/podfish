import { useMutation } from "@tanstack/react-query";
import * as Clipboard from "expo-clipboard";
import { useState } from "react";
import { View } from "react-native";

import { useUsers } from "@/api/queries";
import { request } from "@/api/request";
import type { TUser } from "@/api/types";
import Button from "@/components/Button";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import Text from "@/components/Text";
import { useColors } from "@/theme";

interface TLink {
  description: string;
  url: string;
}

export default function People() {
  const { data: users, error } = useUsers();
  const mutation = useMutation({ mutationFn: createLink });
  return (
    <Page backTo="/you" title="People and invites">
      <View style={{ alignItems: "flex-start" }}>
        <Button icon="person-add" label="Create invite link" loading={mutation.isPending} onPress={() => mutation.mutate(null)} />
      </View>
      <Message error={mutation.error ?? error} />
      {mutation.data && <LinkCard key={mutation.data.url} link={mutation.data} />}
      {users && (
        <SettingsSection title="People">
          {users.map((user) => (
            <SettingsRow detail={user.is_admin ? "Admin" : undefined} key={user.user_id} label={user.username}>
              <Button label="Create reset link" onPress={() => mutation.mutate(user)} variant="secondary" />
            </SettingsRow>
          ))}
        </SettingsSection>
      )}
    </Page>
  );
}

function LinkCard({ link }: { link: TLink }) {
  const colors = useColors();
  const [copied, setCopied] = useState(false);

  async function copy() {
    setCopied(await Clipboard.setStringAsync(link.url));
  }

  return (
    <View style={{ alignItems: "flex-start", backgroundColor: colors.card, borderRadius: 14, gap: 12, padding: 16 }}>
      <Text>{link.description}</Text>
      <Text selectable size={14}>{link.url}</Text>
      <Button icon={copied ? "check" : "content-copy"} label={copied ? "Copied" : "Copy link"} onPress={() => void copy()} />
    </View>
  );
}

/** Makes a password reset link for a user, or an invite if there isn't one. */
async function createLink(user: TUser | null): Promise<TLink> {
  const { url } = await request<{ url: string }>(user ? `/users/${user.user_id}/reset-link` : "/invites", { method: "POST" });
  const description = user
    ? `Send this to ${user.username} to choose a new password. It works once and expires in 24 hours.`
    : "Send this to someone to let them create an account. It works once and expires in 7 days.";
  return { description, url };
}
