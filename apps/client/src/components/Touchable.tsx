import { Pressable, type PressableProps, type StyleProp, type ViewStyle } from "react-native";

interface TProps extends Omit<PressableProps, "style"> {
  style?: StyleProp<ViewStyle>;
}

/** Fades while it's pressed, and a little when a mouse is over it. */
export default function Touchable({ disabled, style, ...props }: TProps) {
  return (
    <Pressable
      {...props}
      disabled={disabled}
      style={(state) => {
        const hovered = "hovered" in state && state.hovered; // Only browsers have this.
        return [style, { opacity: disabled || state.pressed ? 0.6 : hovered ? 0.8 : 1 }];
      }}
    />
  );
}
