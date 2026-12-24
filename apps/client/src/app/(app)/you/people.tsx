import { useMutation } from "@tanstack/react-query";
import * as Clipboard from "expo-clipboard";
import { useState } from "react";
import { View } from "react-native";

import { queryClient, useCancelInvite, useInvites, useRemoveUser, useUsers } from "@/api/queries";
import { request } from "@/api/request";
import type { TUser } from "@/api/types";
import Button from "@/components/Button";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { formatDate } from "@/format";
import { session } from "@/session";
import { useColors } from "@/theme";

interface TLink {
  description: string;
  url: string;
}

export default function People() {
  const { data: users, error: usersError } = useUsers();
  const { data: invites, error: invitesError } = useInvites();
  const me = session.use((state) => state.user);
  const cancelInvite = useCancelInvite();
  const removeUser = useRemoveUser();
  const [removing, setRemoving] = useState<TUser | null>(null);
  const mutation = useMutation({
    mutationFn: createLink,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["invites"] }),
  });
  // The link on screen may be the one that stops working.
  const hideLink = { onSuccess: () => mutation.reset() };

  function confirmRemove(user: TUser) {
    setRemoving(null);
    removeUser.mutate(user.user_id, hideLink);
  }

  return (
    <Page backTo="/you" title="People and invites">
      <View style={{ alignItems: "flex-start" }}>
        <Button icon="person-add" label="Create invite link" loading={mutation.isPending} onPress={() => mutation.mutate(null)} />
      </View>
      <Message error={mutation.error ?? cancelInvite.error ?? removeUser.error ?? usersError ?? invitesError} />
      {mutation.data && <LinkCard key={mutation.data.url} link={mutation.data} />}
      {invites && invites.length > 0 && (
        <SettingsSection title="Unused invites">
          {invites.map((invite) => {
            const label = `Created: ${formatDate(invite.created_at)}`;
            return (
              <SettingsRow detail={`Expires: ${formatDate(invite.expires_at)}`} key={invite.invite_id} label={label}>
                <IconButton
                  color="danger"
                  icon="close"
                  label="Cancel invite"
                  onPress={() => cancelInvite.mutate(invite.invite_id, hideLink)}
                />
              </SettingsRow>
            );
          })}
        </SettingsSection>
      )}
      {users && (
        <SettingsSection title="People">
          {users.map((user) => (
            <SettingsRow detail={user.is_admin ? "Admin" : undefined} key={user.user_id} label={user.username}>
              <Button label="Create reset link" onPress={() => mutation.mutate(user)} variant="secondary" />
              {user.user_id !== me?.user_id && (
                <IconButton color="danger" icon="person-remove" label={`Remove ${user.username}`} onPress={() => setRemoving(user)} />
              )}
            </SettingsRow>
          ))}
        </SettingsSection>
      )}
      {removing && (
        <Sheet onClose={() => setRemoving(null)} title={`Remove ${removing.username}?`}>
          <Text color="dim" style={{ paddingBottom: 8, paddingHorizontal: 20 }}>
            This permanently deletes their account, podcasts, and listening history.
          </Text>
          <SheetItem color="danger" icon="person-remove" label="Remove" onPress={() => confirmRemove(removing)} />
          <SheetItem icon="close" label="Cancel" onPress={() => setRemoving(null)} />
        </Sheet>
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
