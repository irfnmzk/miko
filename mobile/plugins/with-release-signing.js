const { withAppBuildGradle } = require("expo/config-plugins");

const keystoreVariable = "MIKO_ANDROID_KEYSTORE_FILE";

const releaseSigning = `        release {
            storeFile file(System.getenv("MIKO_ANDROID_KEYSTORE_FILE"))
            storePassword System.getenv("MIKO_ANDROID_KEYSTORE_PASSWORD")
            keyAlias System.getenv("MIKO_ANDROID_KEY_ALIAS")
            keyPassword System.getenv("MIKO_ANDROID_KEY_PASSWORD")
        }
`;

function signWithReleaseKey(gradle) {
  const withConfig = gradle.replace(
    "    signingConfigs {\n",
    `    signingConfigs {\n${releaseSigning}`,
  );
  const signed = withConfig.replace(
    /(\n        release \{\n(?:\s*\/\/[^\n]*\n)*\s*)signingConfig signingConfigs\.debug/,
    "$1signingConfig signingConfigs.release",
  );
  if (withConfig === gradle || signed === withConfig) {
    throw new Error("app/build.gradle no longer has the signing blocks this plugin expects.");
  }
  return signed;
}

module.exports = function withReleaseSigning(config) {
  if (!process.env[keystoreVariable]) return config;
  return withAppBuildGradle(config, (next) => {
    next.modResults.contents = signWithReleaseKey(next.modResults.contents);
    return next;
  });
};
