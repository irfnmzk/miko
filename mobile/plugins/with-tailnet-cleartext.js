const fs = require("node:fs");
const path = require("node:path");
const { withAndroidManifest, withDangerousMod } = require("expo/config-plugins");

function networkSecurityConfig(domains) {
  const lines = domains.map(
    (domain) => `        <domain includeSubdomains="true">${domain}</domain>`,
  );
  return `<?xml version="1.0" encoding="utf-8"?>
<network-security-config>
    <base-config cleartextTrafficPermitted="false" />
    <domain-config cleartextTrafficPermitted="true">
${lines.join("\n")}
    </domain-config>
</network-security-config>
`;
}

const releaseDomains = ["ts.net"];
const metroDomains = [...releaseDomains, "localhost", "127.0.0.1"];

function pointManifestAtConfig(config) {
  return withAndroidManifest(config, (next) => {
    const application = next.modResults.manifest.application?.[0];
    if (application == null) throw new Error("AndroidManifest.xml has no application element.");
    application.$ ??= {};
    application.$["android:networkSecurityConfig"] = "@xml/network_security_config";
    return next;
  });
}

function writeInto(sourceSet, text) {
  const folder = path.join(sourceSet, "res", "xml");
  fs.mkdirSync(folder, { recursive: true });
  fs.writeFileSync(path.join(folder, "network_security_config.xml"), text);
}

function writeConfig(config) {
  return withDangerousMod(config, [
    "android",
    async (next) => {
      const sources = path.join(next.modRequest.platformProjectRoot, "app", "src");
      writeInto(path.join(sources, "main"), networkSecurityConfig(releaseDomains));
      writeInto(path.join(sources, "debug"), networkSecurityConfig(metroDomains));
      return next;
    },
  ]);
}

module.exports = function withTailnetCleartext(config) {
  return writeConfig(pointManifestAtConfig(config));
};
