import { View } from "react-native";

import { useColors } from "@/theme";

const HEIGHT = 4;

interface TProps {
  progress: number; // from 0 to 1
}

export default function ProgressBar({ progress }: TProps) {
  const colors = useColors();
  return (
    <View style={{ backgroundColor: colors.line, borderRadius: HEIGHT / 2, height: HEIGHT, overflow: "hidden" }}>
      <View style={{ backgroundColor: colors.accent, height: HEIGHT, width: `${Math.min(progress, 1) * 100}%` }} />
    </View>
  );
}
