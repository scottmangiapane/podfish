import { Platform, useWindowDimensions } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

const WIDE_LAYOUT = 840;
const SIDEWAYS_PHONE = 560; // Upright phones are narrower, even when the keyboard makes them short.

/** Wide windows get more space around things. Sideways phones don't, since they're short. */
export function useIsWide() {
  return useNavigation() === "sidebar";
}

/** The space between a page and its edges. */
export function usePagePadding() {
  return useIsWide() ? 36 : 20;
}

/** The space above a page, including the phone's status bar. */
export function usePageTop() {
  const insets = useSafeAreaInsets();
  return insets.top + (useIsWide() ? 24 : 12);
}

/** Computers and tablets get a sidebar. Phones get tabs, which move to the side when they're turned sideways. */
export function useNavigation() {
  const { height, width } = useWindowDimensions();
  if (height < 500 && width >= SIDEWAYS_PHONE) return "side-tabs";
  return width >= WIDE_LAYOUT ? "sidebar" : "tabs";
}

/** Computers get a play bar with every control, instead of a mini player that opens the full-screen player. */
export function useHasPlayBar() {
  const navigation = useNavigation();
  return Platform.OS === "web" && navigation === "sidebar";
}
