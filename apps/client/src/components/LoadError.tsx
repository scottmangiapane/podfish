import { View } from "react-native";

import Button from "@/components/Button";
import Message from "@/components/Message";
import { connection } from "@/connection";

interface TProps {
  error: unknown;
  onRetry: () => void;
}

/** For pages with an OfflineBar, which already says so if there's no connection. */
export default function LoadError({ error, onRetry }: TProps) {
  const isConnected = connection.use((state) => state.isConnected);
  return (
    <View style={{ alignItems: "flex-start", gap: 16 }}>
      {isConnected && <Message error={error} />}
      <Button label="Try again" onPress={onRetry} variant="secondary" />
    </View>
  );
}
