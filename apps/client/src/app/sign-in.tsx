import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { Platform, Switch, View } from "react-native";

import { parseServerURL, signIn } from "@/api/auth";
import { useAuthOptions } from "@/api/queries";
import AuthPage from "@/components/AuthPage";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";
import { session } from "@/session";
import { useColors } from "@/theme";

const isWeb = Platform.OS === "web";

export default function SignIn() {
  const colors = useColors();
  const [server, setServer] = useState(session.get().serverURL);
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [rememberMe, setRememberMe] = useState(true);
  const { data: options } = useAuthOptions(isWeb);
  const mutation = useMutation({ mutationFn: submit });

  async function submit() {
    if (!isWeb && !server.trim()) throw new Error("Enter your server's address");
    if (!login.trim() || !password) throw new Error("Enter your username and password");
    await signIn(login, password, rememberMe, isWeb ? undefined : parseServerURL(server));
  }

  return (
    <AuthPage title="Sign in">
      {!isWeb && (
        <Field
          hint="If it doesn't use HTTPS, start with http://"
          inputMode="url"
          label="Server address"
          onChangeText={setServer}
          placeholder="podcasts.example.com"
          value={server}
        />
      )}
      <Field autoComplete="username" label="Username or email" onChangeText={setLogin} value={login} />
      <Field
        autoComplete="current-password"
        label="Password"
        onChangeText={setPassword}
        onSubmitEditing={() => mutation.mutate()}
        secureTextEntry
        value={password}
      />
      {isWeb && (
        <View style={{ alignItems: "center", flexDirection: "row", justifyContent: "space-between", minHeight: 44 }}>
          <Text>Stay signed in</Text>
          <Switch
            accessibilityLabel="Stay signed in"
            onValueChange={setRememberMe}
            thumbColor="#ffffff"
            trackColor={{ false: colors.line, true: colors.accent }}
            value={rememberMe}
            {...{ activeThumbColor: "#ffffff" }} // thumbColor only covers "off" on web.
          />
        </View>
      )}
      <Message error={mutation.error} />
      <Button label="Sign in" loading={mutation.isPending} onPress={() => mutation.mutate()} />
      {isWeb && options && (
        options.email_reset_enabled
          ? <TextLink href="/forgot-password" label="Forgot your password?" />
          : <Text color="dim" size={14} style={{ textAlign: "center" }}>Forgot your password? Ask your admin for a reset link.</Text>
      )}
    </AuthPage>
  );
}
