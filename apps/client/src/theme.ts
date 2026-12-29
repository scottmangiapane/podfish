import { requireOptionalNativeModule } from "expo";
import { createContext, useContext } from "react";
import { Platform, useColorScheme, useWindowDimensions } from "react-native";

import { read, write } from "@/storage";
import { createStore } from "@/store";

export type TAppearance = "system" | "light" | "dark";
export type TColors = typeof light;

const WIDE_LAYOUT = 840;
const SIDEWAYS_PHONE = 560; // Upright phones are narrower, even when the keyboard makes them short.

// What keeps covers and the player from blending in to the page. Shadows wouldn't show up in the dark theme.
const DARK_EDGE = "0 0 0 1px rgba(255, 255, 255, 0.08)";
const LIGHT_EDGE = "0 1px 3px rgba(0, 0, 0, 0.2), 0 3px 10px rgba(0, 0, 0, 0.12)";

// Gaps, padding, and sizes are multiples of 4.
export const RADIUS = { small: 8, medium: 12, large: 20 };

// The backgrounds are also in app.json and public/index.html, for while the app is loading.
const light = {
  accent: "#0b6e69",
  background: "#ffffff",
  card: "#edf2f1",
  danger: "#b3261e",
  dim: "#56615f",
  edge: LIGHT_EDGE,
  edgeAbove: "0 -2px 16px rgba(0, 0, 0, 0.12)", // For what's at the bottom of the screen.
  edgeRaised: `${LIGHT_EDGE}, 0 10px 28px rgba(0, 0, 0, 0.25)`,
  line: "#dde4e2",
  onAccent: "#ffffff",
  player: "#ffffff", // The play bar and mini player.
  selected: "#d5ecea",
  sidebar: "#f3f6f5",
  text: "#121817",
};

const dark: TColors = {
  accent: "#4fd1c5",
  background: "#12141b",
  card: "#232733",
  danger: "#ff9d94",
  dim: "#a6abba",
  edge: DARK_EDGE,
  edgeAbove: DARK_EDGE,
  edgeRaised: DARK_EDGE,
  line: "#2d3240",
  onAccent: "#06201e",
  player: "#232733",
  selected: "#173c46",
  sidebar: "#191c25",
  text: "#f3f4f8",
};

/** For on top of a cover's color, where solid grays would look out of place. */
export const lightTinted: TColors = {
  ...light,
  card: "rgba(18, 24, 23, 0.07)",
  line: "rgba(18, 24, 23, 0.18)",
};

export const darkTinted: TColors = {
  ...dark,
  card: "rgba(255, 255, 255, 0.14)",
  dim: "#d3d6df",
  line: "rgba(255, 255, 255, 0.22)",
};

/** Whether what's inside is on top of a cover's color. */
export const TintedContext = createContext(false);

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
  const isDark = useIsDark();
  const isTinted = useContext(TintedContext);
  if (isTinted) return isDark ? darkTinted : lightTinted;
  return isDark ? dark : light;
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
