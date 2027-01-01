import { requireOptionalNativeModule } from "expo";
import { createContext, useContext } from "react";
import { useColorScheme } from "react-native";

import { read, write } from "@/storage";
import { createStore } from "@/store";

export type TAppearance = "system" | "light" | "dark";
export type TColors = typeof light;

// Gaps, padding, and sizes are multiples of 4.
export const RADIUS = { small: 8, medium: 12, large: 20 };

// The backgrounds are also in app.json and public/index.html, for while the app is loading. So are the accents, in
// public/index.html, for the keyboard outline.
const light = {
  accent: "#0b6e69",
  background: "#ffffff",
  border: "#85908d", // For text fields. Light enough not to stand out, but still easy to see.
  card: "#edf2f1",
  danger: "#b3261e",
  dim: "#56615f",
  edge: "0 0 0 1px rgba(0, 0, 0, 0.1)", // Keeps covers and the mini player from blending in to the page.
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
  border: "#697083",
  card: "#232733",
  danger: "#ff9d94",
  dim: "#a6abba",
  edge: "0 0 0 1px rgba(255, 255, 255, 0.08)",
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
