const fs = require("node:fs");
const path = require("node:path");
const { withAndroidManifest, withDangerousMod } = require("expo/config-plugins");

const networkSecurityConfig = `<?xml version="1.0" encoding="utf-8"?>
<network-security-config>
    <base-config cleartextTrafficPermitted="true" />
</network-security-config>
`;

function pointManifestAtConfig(config) {
  return withAndroidManifest(config, (next) => {
    const application = next.modResults.manifest.application?.[0];
    if (application == null) throw new Error("AndroidManifest.xml has no application element.");
    application.$ ??= {};
    application.$["android:networkSecurityConfig"] = "@xml/network_security_config";
    return next;
  });
}

function writeConfig(config) {
  return withDangerousMod(config, [
    "android",
    async (next) => {
      const folder = path.join(
        next.modRequest.platformProjectRoot,
        "app",
        "src",
        "main",
        "res",
        "xml",
      );
      fs.mkdirSync(folder, { recursive: true });
      fs.writeFileSync(path.join(folder, "network_security_config.xml"), networkSecurityConfig);
      return next;
    },
  ]);
}

module.exports = function withPlainHttp(config) {
  return writeConfig(pointManifestAtConfig(config));
};
