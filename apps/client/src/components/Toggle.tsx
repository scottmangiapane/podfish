import { Switch } from "react-native";

import { useColors } from "@/theme";

interface TProps {
  label: string;
  onChange: (value: boolean) => void;
  value: boolean;
}

export default function Toggle({ label, onChange, value }: TProps) {
  const colors = useColors();
  return (
    <Switch
      accessibilityLabel={label}
      onValueChange={onChange}
      thumbColor="#ffffff"
      trackColor={{ false: colors.border, true: colors.accent }}
      value={value}
      {...{ activeThumbColor: "#ffffff" }} // thumbColor only covers "off" on web.
    />
  );
}
