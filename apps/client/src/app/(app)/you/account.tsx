import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { View } from "react-native";

import { checkNewPassword } from "@/api/auth";
import { request } from "@/api/request";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";

export default function Account() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const mutation = useMutation({
    mutationFn: async () => {
      if (!current) throw new Error("Enter your current password");
      checkNewPassword(next);
      await request("/users/me/password", { body: { current_password: current, new_password: next }, method: "PUT" });
    },
    onSuccess: () => {
      setCurrent("");
      setNext("");
    },
  });
  return (
    <Page backTo="/you" title="Change password">
      <Text color="dim">This signs you out on your other devices.</Text>
      <Field autoComplete="current-password" label="Current password" onChangeText={setCurrent} secureTextEntry value={current} />
      <Field
        autoComplete="new-password"
        hint="At least 8 characters"
        label="New password"
        onChangeText={setNext}
        onSubmitEditing={() => mutation.mutate()}
        secureTextEntry
        value={next}
      />
      <Message error={mutation.error} text={mutation.isSuccess ? "Password changed." : undefined} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Change password" loading={mutation.isPending} onPress={() => mutation.mutate()} />
      </View>
    </Page>
  );
}
