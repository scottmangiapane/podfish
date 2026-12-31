import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { resetPassword } from "@/api/auth";
import AuthPage from "@/components/AuthPage";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";
import { useLinkToken } from "@/hooks/useLinkToken";

export default function ResetPassword() {
  const token = useLinkToken();
  const [password, setPassword] = useState("");
  const mutation = useMutation({ mutationFn: () => resetPassword(token, password) });

  if (!token || mutation.isSuccess) {
    return (
      <AuthPage title={token ? "Password changed" : "Reset your password"}>
        <Text>
          {token ? "You can now sign in with your new password." : "Open the reset link you were sent in a browser."}
        </Text>
        <TextLink href="/" label="Go to sign in" />
      </AuthPage>
    );
  }
  return (
    <AuthPage subtitle="This signs you out on all of your devices." title="Choose a new password">
      <Field
        autoComplete="new-password"
        hint="At least 8 characters"
        label="New password"
        onChangeText={setPassword}
        onSubmitEditing={() => mutation.mutate()}
        secureTextEntry
        value={password}
      />
      <Message error={mutation.error} />
      <Button label="Change password" loading={mutation.isPending} onPress={() => mutation.mutate()} />
    </AuthPage>
  );
}
