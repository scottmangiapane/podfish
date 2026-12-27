import * as Clipboard from "expo-clipboard";
import { useState } from "react";
import { View } from "react-native";

import type { TUser } from "@/api/types";
import { useCancelInvite, useCreateLink, useInvites, useRemoveUser, useTrustUser, useUsers } from "@/api/users";
import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { formatDate } from "@/format";
import { session } from "@/session";
import { RADIUS, useColors } from "@/theme";

export default function People() {
  const users = useUsers();
  const invites = useInvites();
  const me = session.use((state) => state.user);
  const cancelInvite = useCancelInvite();
  const removeUser = useRemoveUser();
  const trustUser = useTrustUser();
  const [chosen, setChosen] = useState<TUser | null>(null);
  const [removing, setRemoving] = useState<TUser | null>(null);
  const createLink = useCreateLink();
  // The link on screen may be the one that stops working.
  const hideLink = { onSuccess: () => createLink.reset() };

  function createResetLink(user: TUser) {
    setChosen(null);
    createLink.mutate(user);
  }

  function trust(user: TUser) {
    setChosen(null);
    trustUser.mutate({ id: user.user_id, trusted: !user.is_trusted });
  }

  function askToRemove(user: TUser) {
    setChosen(null);
    setRemoving(user);
  }

  function confirmRemove(user: TUser) {
    setRemoving(null);
    removeUser.mutate(user.user_id, hideLink);
  }

  return (
    <Page backTo="/you" title="People and invites">
      <View style={{ alignItems: "flex-start" }}>
        <Button icon="person-add" label="Create invite link" loading={createLink.isPending} onPress={() => createLink.mutate(null)} />
      </View>
      <Message error={createLink.error ?? cancelInvite.error ?? removeUser.error ?? trustUser.error} />
      {createLink.data && <LinkCard key={createLink.data.url} {...createLink.data} />}
      {(!users.data || !invites.data) && <LoadStatus query={users.data ? invites : users} />}
      {invites.data && invites.data.length > 0 && (
        <SettingsSection title="Unused invites">
          {invites.data.map((invite) => {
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
      {users.data && (
        <SettingsSection title="People">
          {users.data.map((user) => (
            <SettingsRow detail={user.is_admin ? "Admin" : user.is_trusted ? "Trusted" : undefined} key={user.user_id} label={user.username}>
              <IconButton color="dim" icon="more-horiz" label={`Options for ${user.username}`} onPress={() => setChosen(user)} />
            </SettingsRow>
          ))}
        </SettingsSection>
      )}
      {chosen && (
        <Sheet onClose={() => setChosen(null)} title={chosen.username}>
          <SheetItem icon="lock-reset" label="Create password reset link" onPress={() => createResetLink(chosen)} />
          {!chosen.is_admin && (
            <SheetItem
              icon={chosen.is_trusted ? "cloud-off" : "cloud-upload"}
              label={chosen.is_trusted ? "Stop trusting to save on server" : "Trust to save on server"}
              onPress={() => trust(chosen)}
            />
          )}
          {chosen.user_id !== me?.user_id && (
            <SheetItem color="danger" icon="person-remove" label="Remove" onPress={() => askToRemove(chosen)} />
          )}
        </Sheet>
      )}
      {removing && (
        <ConfirmSheet
          icon="person-remove"
          label="Remove"
          message="This permanently deletes their account, podcasts, and listening history."
          onCancel={() => setRemoving(null)}
          onConfirm={() => confirmRemove(removing)}
          title={`Remove ${removing.username}?`}
        />
      )}
    </Page>
  );
}

function LinkCard({ url, user }: { url: string; user: TUser | null }) {
  const colors = useColors();
  const [copied, setCopied] = useState(false);

  async function copy() {
    setCopied(await Clipboard.setStringAsync(url));
  }

  return (
    <View style={{ alignItems: "flex-start", backgroundColor: colors.card, borderRadius: RADIUS.medium, gap: 12, padding: 16 }}>
      <Text>
        {user
          ? `Send this to ${user.username} to choose a new password. It works once and expires in 24 hours.`
          : "Send this to someone to let them create an account. It works once and expires in 7 days."}
      </Text>
      <Text selectable size={14}>{url}</Text>
      <Button icon={copied ? "check" : "content-copy"} label={copied ? "Copied" : "Copy link"} onPress={() => void copy()} />
    </View>
  );
}
