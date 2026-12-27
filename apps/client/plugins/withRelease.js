const { withAppBuildGradle } = require("expo/config-plugins");

// The key and its password are in keystore.properties, which is never committed. Without it, like when
// someone else builds the app, it's signed with the debug key from the template instead.
const LOAD_KEYSTORE = `def keystoreFile = file("$rootDir/../keystore.properties")
def keystore = new Properties()
if (keystoreFile.exists()) keystoreFile.withInputStream { keystore.load(it) }

`;
const SIGNING_CONFIG = `
        release {
            if (keystoreFile.exists()) {
                storeFile file(keystore.storeFile)
                storePassword keystore.storePassword
                keyAlias 'podfish'
                keyPassword keystore.storePassword
            }
        }`;

/** Signs release builds, and numbers them so that Android can tell which is newer. */
module.exports = function withRelease(config) {
  const [major, minor, patch] = config.version.split(".").map(Number);
  config.android.versionCode = major * 10_000 + minor * 100 + patch; // 1.2.3 becomes 10203.
  return withAppBuildGradle(config, ({ modResults, ...rest }) => {
    let contents = replaceOnce(modResults.contents, /^android \{/m, (start) => LOAD_KEYSTORE + start);
    contents = replaceOnce(contents, /signingConfigs \{/, (start) => start + SIGNING_CONFIG);
    contents = replaceOnce(
      contents,
      /(\n {8}release \{(?:\s*\/\/.*)*\s*)signingConfig signingConfigs\.debug/,
      (_, start) => `${start}signingConfig keystoreFile.exists() ? signingConfigs.release : signingConfigs.debug`,
    );
    return { ...rest, modResults: { ...modResults, contents } };
  });
};

/** Fails if Expo's template has changed, instead of quietly using the wrong key. */
function replaceOnce(text, pattern, replacement) {
  if (!pattern.test(text)) throw new Error(`The Android template doesn't have ${pattern}`);
  return text.replace(pattern, replacement);
}
