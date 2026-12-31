import { contrast, mix, tint } from "@/covers/tint";
import { darkTinted, lightTinted } from "@/theme";

test("mixes colors", () => {
  expect(mix("#000000", "#ff8000", 0)).toBe("#000000");
  expect(mix("#000000", "#ff8000", 0.5)).toBe("#804000");
  expect(mix("#000000", "#ff8000", 1)).toBe("#ff8000");
});

test("measures contrast", () => {
  expect(contrast("#ffffff", "#000000")).toBeCloseTo(21);
  expect(contrast("#767676", "#ffffff")).toBeCloseTo(4.54, 1);
});

test.each([["dark", darkTinted], ["light", lightTinted]])("keeps text readable on any %s tint", (_, colors) => {
  for (const color of ["#000000", "#ffffff", "#ff0000", "#00ff00", "#0000ff", "#ffff00", "#00ffff", "#ff00ff", "#5b4bd6"]) {
    const background = tint(color, colors);
    for (const text of [colors.accent, colors.danger, colors.dim, colors.text]) {
      expect(contrast(background, text)).toBeGreaterThanOrEqual(4.5);
    }
  }
  expect(tint("#5b4bd6", colors)).not.toBe(colors.background);
  expect(tint("#092f09", colors)).toBe(tint("#21aa21", colors)); // Dark covers get as much color as others.
});
