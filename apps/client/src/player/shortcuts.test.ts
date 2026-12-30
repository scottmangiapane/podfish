/* eslint-disable @typescript-eslint/no-require-imports -- Imports can't load the app a second time. */
import { makeTrack, openApp, resetDevice, type TApp } from "@/testing/app";

// There's no browser here, so these stand in for the few parts of it that matter.
interface TElement {
  clientWidth: number;
  matches: (selectors: string) => boolean;
  overflowX: string;
  parentElement: TElement | null;
  scrollWidth: number;
}

const page = makeElement("body");
let app: TApp;
let isMenuOpen: boolean;
let listeners: Record<string, (event: object) => void>;

beforeEach(() => {
  jest.useFakeTimers();
  resetDevice();
  app = openApp();
  isMenuOpen = false;
  listeners = {};
  Object.assign(globalThis, {
    addEventListener: (name: string, listener: () => void) => void (listeners[name] = listener),
    document: { querySelector: () => isMenuOpen ? {} : null },
    getComputedStyle: ({ overflowX }: TElement) => ({ overflowX }),
  });
  const { Platform } = require("react-native") as typeof import("react-native");
  jest.replaceProperty(Platform, "OS", "web");
  const { startShortcuts } = require("@/player/shortcuts") as typeof import("@/player/shortcuts");
  startShortcuts();
  jest.restoreAllMocks();
  app.play(makeTrack("a"));
  app.playback.seekTo(100);
});

afterEach(() => jest.useRealTimers());

const position = () => app.playback.get().position;

function makeElement(selector: string, parentElement: TElement | null = null): TElement {
  const matches = (selectors: string) => selectors.split(", ").includes(selector);
  return { clientWidth: 100, matches, overflowX: "visible", parentElement, scrollWidth: 100 };
}

function press(key: string, options: object = {}, target = page) {
  const event = { key, preventDefault: jest.fn(), stopPropagation: jest.fn(), target, ...options };
  listeners.keydown(event);
  return event.preventDefault.mock.calls.length > 0; // Whether it was used.
}

test("the arrows skip like the buttons do", () => {
  expect(press("ArrowRight")).toBe(true);
  expect(position()).toBe(130);
  press("ArrowLeft");
  expect(position()).toBe(120);
});

test("holding one down skips at a steady pace", () => {
  press("ArrowRight");
  for (let ms = 0; ms < 1000; ms += 25) {
    jest.advanceTimersByTime(25);
    press("ArrowRight", { repeat: true });
  }
  expect(position()).toBe(100 + 5 * 30);
});

test.each(["altKey", "ctrlKey", "metaKey", "shiftKey"])("%s leaves the arrows to the browser", (modifier) => {
  expect(press("ArrowLeft", { [modifier]: true })).toBe(false);
  expect(position()).toBe(100);
});

test.each(["input", "[role=radio]"])("%s keeps the arrows", (selector) => {
  expect(press("ArrowLeft", {}, makeElement(selector))).toBe(false);
  expect(position()).toBe(100);
});

test("the arrows do nothing while a menu is open", () => {
  isMenuOpen = true;
  expect(press("ArrowLeft")).toBe(false);
  expect(position()).toBe(100);
});

test("a row that scrolls sideways keeps the arrows, but only after using Tab", () => {
  const button = makeElement("button", { ...makeElement("div", page), overflowX: "auto", scrollWidth: 500 });
  press("Tab");
  press("ArrowLeft", {}, button);
  expect(position()).toBe(100);
  listeners.pointerdown({});
  press("ArrowLeft", {}, button);
  expect(position()).toBe(90);
});

test("the spacebar plays and pauses, except on a button reached with Tab", () => {
  const button = makeElement("button");
  expect(press(" ", {}, button)).toBe(true);
  expect(app.audio.pause).toHaveBeenCalledTimes(1);
  press("Tab");
  expect(press(" ", {}, button)).toBe(false);
  expect(app.audio.pause).toHaveBeenCalledTimes(1);
});

test("nothing happens without an episode", () => {
  app.playback.unload();
  expect(press("ArrowLeft")).toBe(false);
  expect(press(" ")).toBe(false);
});
