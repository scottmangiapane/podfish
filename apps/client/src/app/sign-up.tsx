import { useMutation } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useState } from "react";

import { checkNewPassword, signUp } from "@/api/auth";
import AuthPage from "@/components/AuthPage";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";
import { useLinkToken } from "@/linkToken";

export default function SignUp() {
  const token = useLinkToken();
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const mutation = useMutation({
    mutationFn: async () => {
      if (!username.trim()) throw new Error("Choose a username");
      checkNewPassword(password);
      await signUp(token, username, email, password);
    },
    onSuccess: () => router.replace("/"),
  });

  if (!token) {
    return (
      <AuthPage title="Create your account">
        <Text size={16}>You need an invite link to create an account. Ask your admin for one, then open it in a browser.</Text>
        <TextLink href="/" label="Go to sign in" />
      </AuthPage>
    );
  }
  return (
    <AuthPage title="Create your account">
      <Field autoComplete="username" label="Username" onChangeText={setUsername} value={username} />
      <Field
        autoComplete="email"
        hint="Optional. Lets you reset your password by email, if your server supports it."
        inputMode="email"
        label="Email"
        onChangeText={setEmail}
        value={email}
      />
      <Field
        autoComplete="new-password"
        hint="At least 8 characters"
        label="Password"
        onChangeText={setPassword}
        onSubmitEditing={() => mutation.mutate()}
        secureTextEntry
        value={password}
      />
      <Message error={mutation.error} />
      <Button label="Create account" loading={mutation.isPending} onPress={() => mutation.mutate()} />
    </AuthPage>
  );
}
