import { ActivityIndicator, View } from "react-native";

import Button from "@/components/Button";
import Message from "@/components/Message";
import { connection } from "@/connection";
import { useColors } from "@/theme";

interface TProps {
  hasOfflineBar?: boolean; // It already says so if there's no connection.
  query: { error: unknown; isFetching: boolean; refetch: () => unknown };
}

/** What to show until something has loaded. */
export default function LoadStatus({ hasOfflineBar = false, query }: TProps) {
  const colors = useColors();
  const isConnected = connection.use((state) => state.isConnected);
  if (!query.error) return <ActivityIndicator color={colors.accent} style={{ marginVertical: 20 }} />;
  return (
    <View style={{ alignItems: "flex-start", gap: 16 }}>
      {(isConnected || !hasOfflineBar) && <Message error={query.error} />}
      <Button label="Try again" loading={query.isFetching} onPress={() => void query.refetch()} variant="secondary" />
    </View>
  );
}
