import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { Platform, Switch, View } from "react-native";

import { parseServerURL, signIn } from "@/api/auth";
import { useNeedsSetup } from "@/api/queries";
import AuthPage from "@/components/AuthPage";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Text from "@/components/Text";
import { session } from "@/session";
import { useColors } from "@/theme";

const isWeb = Platform.OS === "web";

export default function SignIn() {
  const colors = useColors();
  const [server, setServer] = useState(session.get().serverURL);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [rememberMe, setRememberMe] = useState(true);
  const mutation = useMutation({ mutationFn: submit });
  const needsSetup = useNeedsSetup(isWeb); // The apps don't know which server to ask yet.

  async function submit() {
    if (!isWeb && !server.trim()) throw new Error("Enter your server's address");
    if (!username.trim() || !password) throw new Error("Enter your username and password");
    await signIn(username, password, rememberMe, isWeb ? undefined : parseServerURL(server));
  }

  return (
    <AuthPage
      subtitle={needsSetup ? "No accounts yet. To create the first one, open the setup link in the server's logs." : undefined}
      title="Sign in"
    >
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
      <Field autoComplete="username" label="Username" onChangeText={setUsername} value={username} />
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
      <Text color="dim" size={14} style={{ textAlign: "center" }}>Forgot your password? Ask your admin for a reset link.</Text>
    </AuthPage>
  );
}
