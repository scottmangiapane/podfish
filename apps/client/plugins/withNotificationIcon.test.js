const fs = require("fs");
const path = require("path");

const { LIBRARY_ICON } = require("./withNotificationIcon");

const SERVICE = "android/src/main/java/expo/modules/audio/service/AudioControlsService.kt";

// Otherwise, nobody would notice an update bringing back the library's own icon.
test("expo-audio still uses the icon that we replace", () => {
  const folder = path.dirname(require.resolve("expo-audio/package.json"));
  const source = fs.readFileSync(path.join(folder, SERVICE), "utf8");
  const icons = [...source.matchAll(/setSmallIcon\((.*)\)/g)].map(([, icon]) => icon.split(".").pop());
  expect([...new Set(icons)]).toEqual([LIBRARY_ICON]);
});
