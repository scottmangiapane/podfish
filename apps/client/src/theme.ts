import { Platform, useColorScheme, useWindowDimensions } from "react-native";

import { read, write } from "@/storage";
import { createStore } from "@/store";

export type TAppearance = "system" | "light" | "dark";
export type TColors = typeof light;

const WIDE_LAYOUT = 840;

// Gaps, padding, and sizes are multiples of 4.
export const RADIUS = { small: 8, medium: 12, large: 20 };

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

const store = createStore({ appearance: read<TAppearance>("appearance", "system") });

export function setAppearance(appearance: TAppearance) {
  write("appearance", appearance);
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

/** Wide windows get a sidebar instead of tabs. */
export function useIsWide() {
  return useWindowDimensions().width >= WIDE_LAYOUT;
}

/** The space between a page and its edges. */
export function usePagePadding() {
  return useIsWide() ? 36 : 20;
}

/** Phones that are turned sideways don't have room for a list of podcasts in the sidebar. */
export function useIsShort() {
  return useWindowDimensions().height < 500;
}

/** Computers get a play bar with every control, instead of a mini player that opens the full-screen player. */
export function useHasPlayBar() {
  const isShort = useIsShort();
  const isWide = useIsWide();
  return Platform.OS === "web" && isWide && !isShort;
}
