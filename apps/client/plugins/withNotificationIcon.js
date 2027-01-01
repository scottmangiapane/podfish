const { withDangerousMod } = require("expo/config-plugins");
const fs = require("fs");
const path = require("path");

// expo-audio always uses this icon from Android's media library, and doesn't have a setting for it. Apps can replace
// a library's images by having one with the same name and folder. If the name ever changes, the original shows up again.
const LIBRARY_ICON = "media3_icon_circular_play";

/** Shows the fish in the system's media controls. Android only uses the shape, and colors it in by itself. */
module.exports = function withNotificationIcon(config) {
  return withDangerousMod(config, ["android", (config) => {
    const { platformProjectRoot, projectRoot } = config.modRequest;
    const folder = path.join(platformProjectRoot, "app/src/main/res/drawable");
    fs.mkdirSync(folder, { recursive: true });
    fs.copyFileSync(path.join(projectRoot, "assets/notification-icon.png"), path.join(folder, `${LIBRARY_ICON}.png`));
    return config;
  }]);
};

module.exports.LIBRARY_ICON = LIBRARY_ICON;
