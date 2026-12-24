import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { View } from "react-native";

import { checkCurrentPassword, checkNewPassword } from "@/api/auth";
import { request } from "@/api/request";
import type { TUser } from "@/api/types";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";
import { session } from "@/session";

export default function Account() {
  return (
    <Page backTo="/you" title="Password and email">
      <PasswordForm />
      <EmailForm />
    </Page>
  );
}

function PasswordForm() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const mutation = useMutation({
    mutationFn: async () => {
      checkCurrentPassword(current);
      checkNewPassword(next);
      await request("/users/me/password", { body: { current_password: current, new_password: next }, method: "PUT" });
    },
    onSuccess: () => {
      setCurrent("");
      setNext("");
    },
  });
  return (
    <View style={{ gap: 14 }}>
      <Text role="heading" size={20} weight="bold">Change password</Text>
      <Text color="dim">This signs you out on your other devices.</Text>
      <Field autoComplete="current-password" label="Current password" onChangeText={setCurrent} secureTextEntry value={current} />
      <Field autoComplete="new-password" hint="At least 8 characters" label="New password" onChangeText={setNext} secureTextEntry value={next} />
      <Message error={mutation.error} text={mutation.isSuccess ? "Password changed." : undefined} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Change password" loading={mutation.isPending} onPress={() => mutation.mutate()} />
      </View>
    </View>
  );
}

function EmailForm() {
  const [email, setEmail] = useState(session.get().user?.email ?? "");
  const [password, setPassword] = useState("");
  const mutation = useMutation({
    mutationFn: async () => {
      checkCurrentPassword(password);
      return request<TUser>("/users/me/email", { body: { current_password: password, email }, method: "PUT" });
    },
    onSuccess: (user) => {
      session.setUser(user);
      setEmail(user.email ?? "");
      setPassword("");
    },
  });
  return (
    <View style={{ gap: 14, marginTop: 16 }}>
      <Text role="heading" size={20} weight="bold">Email</Text>
      <Field
        autoComplete="email"
        hint="Optional. Leave it empty to remove it."
        inputMode="email"
        label="Email"
        onChangeText={setEmail}
        value={email}
      />
      <Field autoComplete="current-password" label="Confirm your password" onChangeText={setPassword} secureTextEntry value={password} />
      <Message error={mutation.error} text={mutation.data && (mutation.data.email ? "Email saved." : "Email removed.")} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Save email" loading={mutation.isPending} onPress={() => mutation.mutate()} />
      </View>
    </View>
  );
}
