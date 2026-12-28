import type { TColors } from "@/theme";

const MIN_CONTRAST = 4.5; // For text, from the accessibility guidelines.
const MIN_BRIGHTNESS = 170; // For the strongest of red, green, and blue. Darker colors would hardly show up.
const STRENGTH = 0.46;

/** Mixes a cover's color into the background, as much as it can while text stays readable. */
export function tint(color: string, colors: TColors) {
  const bright = brighten(color);
  const texts = [colors.accent, colors.danger, colors.dim];
  for (let strength = STRENGTH; strength > 0; strength -= 0.02) {
    const mixed = mix(colors.background, bright, strength);
    if (texts.every((text) => contrast(mixed, text) >= MIN_CONTRAST)) return mixed;
  }
  return colors.background;
}

function brighten(color: string) {
  const parts = parse(color);
  const scale = Math.max(1, MIN_BRIGHTNESS / Math.max(1, ...parts));
  return format(parts.map((value) => value * scale));
}

/** The colors are like "#1a2b3c". An amount of 0 is the first one, and 1 is the second. */
export function mix(from: string, to: string, amount: number) {
  const end = parse(to);
  return format(parse(from).map((value, i) => value + (end[i] - value) * amount));
}

export function contrast(a: string, b: string) {
  const [dark, light] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (light + 0.05) / (dark + 0.05);
}

function luminance(color: string) {
  const [red, green, blue] = parse(color).map((value) => {
    const part = value / 255;
    return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function parse(color: string) {
  return [1, 3, 5].map((start) => parseInt(color.slice(start, start + 2), 16));
}

function format(parts: number[]) {
  return `#${parts.map((value) => Math.round(value).toString(16).padStart(2, "0")).join("")}`;
}
