// Stands in for the native parts, which don't exist while testing.

const storage = new Map<string, string>();

Object.defineProperty(globalThis, "localStorage", {
  value: {
    clear: () => storage.clear(),
    getItem: (name: string) => storage.get(name) ?? null,
    removeItem: (name: string) => void storage.delete(name),
    setItem: (name: string, value: string) => void storage.set(name, value),
  },
});

jest.mock("expo-sqlite/localStorage/install", () => ({}));
jest.mock("expo-secure-store", () => ({
  deleteItemAsync: jest.fn(async () => {}),
  getItem: () => "token",
  setItem: jest.fn(),
}));
jest.mock("expo-image", () => ({ Image: { loadAsync: jest.fn(async () => ({})) } }));
jest.mock("@/player/lockScreenCover", () => ({ getLockScreenCover: async () => undefined }));
jest.mock("@/player/downloader", () => ({
  downloader: {
    getAll: jest.fn(async () => []),
    getUri: jest.fn(() => null),
    remove: jest.fn(),
    start: jest.fn(),
  },
}));
jest.mock("@/player/headphones", () => ({ headphones: null }));
jest.mock("expo-audio", () => {
  const player = {
    addListener: jest.fn(),
    clearLockScreenControls: jest.fn(),
    pause: jest.fn(),
    play: jest.fn(),
    replace: jest.fn(),
    seekTo: jest.fn(async () => {}),
    setActiveForLockScreen: jest.fn(),
    setPlaybackRate: jest.fn(),
    updateLockScreenMetadata: jest.fn(),
    volume: 1,
  };
  return { createAudioPlayer: () => player, setAudioModeAsync: async () => {} };
});
