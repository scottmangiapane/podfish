import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { request } from "@/api/request";
import AuthPage from "@/components/AuthPage";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";

export default function ForgotPassword() {
  const [login, setLogin] = useState("");
  const mutation = useMutation({
    mutationFn: async () => {
      if (!login.trim()) throw new Error("Enter your username or email");
      await request("/auth/reset-password", { body: { login }, method: "POST" });
    },
  });

  return (
    <AuthPage title="Forgot your password?">
      {mutation.isSuccess ? (
        <Text role="alert" size={16}>
          If that account has an email address, a reset link is on its way. If nothing arrives, ask your admin for a link.
        </Text>
      ) : (
        <>
          <Field autoComplete="username" label="Username or email" onChangeText={setLogin} onSubmitEditing={() => mutation.mutate()} value={login} />
          <Message error={mutation.error} />
          <Button label="Email me a link" loading={mutation.isPending} onPress={() => mutation.mutate()} />
        </>
      )}
      <TextLink href="/sign-in" label="Back to sign in" />
    </AuthPage>
  );
}
