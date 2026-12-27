import { requireOptionalNativeModule } from "expo";
import { Platform, useColorScheme, useWindowDimensions } from "react-native";

import { read, write } from "@/storage";
import { createStore } from "@/store";

export type TAppearance = "system" | "light" | "dark";
export type TColors = typeof light;

const WIDE_LAYOUT = 840;
const SIDEWAYS_PHONE = 560; // Upright phones are narrower, even when the keyboard makes them short.

// Gaps, padding, and sizes are multiples of 4.
export const RADIUS = { small: 8, medium: 12, large: 20 };

// The backgrounds are also in app.json and public/index.html, for while the app is loading.
const light = {
  accent: "#0b6e69",
  background: "#ffffff",
  card: "#edf2f1",
  coverBorder: "rgba(0, 0, 0, 0.15)",
  danger: "#b3261e",
  dim: "#56615f",
  line: "#dde4e2",
  onAccent: "#ffffff",
  selected: "#d5ecea",
  sidebar: "#f3f6f5",
  text: "#121817",
};

const dark: TColors = {
  accent: "#4fd1c5",
  background: "#12141b",
  card: "#232733",
  coverBorder: "rgba(255, 255, 255, 0.15)",
  danger: "#ff9d94",
  dim: "#a6abba",
  line: "#2d3240",
  onAccent: "#06201e",
  selected: "#173c46",
  sidebar: "#191c25",
  text: "#f3f4f8",
};

interface TNativeAppearance {
  setAppearance(appearance: TAppearance): void;
}

/** Our own Android module, in modules/appearance, for the screen it shows while loading. It's null on other platforms. */
const nativeAppearance = requireOptionalNativeModule<TNativeAppearance>("PodfishAppearance");

const store = createStore({ appearance: read<TAppearance>("appearance", "system") });
nativeAppearance?.setAppearance(store.get().appearance);

export function setAppearance(appearance: TAppearance) {
  write("appearance", appearance);
  nativeAppearance?.setAppearance(appearance);
  store.set({ appearance });
}

export function useAppearance() {
  return store.use((state) => state.appearance);
}

export function useIsDark() {
  const appearance = useAppearance();
  const system = useColorScheme();
  return (appearance === "system" ? system : appearance) === "dark";
}

export function useColors() {
  return useIsDark() ? dark : light;
}

/** Wide windows get more space around things. */
export function useIsWide() {
  return useWindowDimensions().width >= WIDE_LAYOUT;
}

/** The space between a page and its edges. */
export function usePagePadding() {
  return useIsWide() ? 36 : 20;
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
