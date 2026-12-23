const { withGradleProperties } = require("expo/config-plugins");

const phoneOnly = { reactNativeArchitectures: "arm64-v8a" };

const lightBuild = {
  ...phoneOnly,
  "org.gradle.jvmargs": "-Xmx2048m -XX:MaxMetaspaceSize=512m",
  "org.gradle.parallel": "false",
  "org.gradle.workers.max": "2",
  "org.gradle.daemon": "false",
  "kotlin.daemon.jvmargs": "-Xmx1024m",
};

function setProperty(properties, key, value) {
  const existing = properties.find((item) => item.type === "property" && item.key === key);
  if (existing) {
    existing.value = value;
    return;
  }
  properties.push({ type: "property", key, value });
}

module.exports = function withLightBuild(config) {
  return withGradleProperties(config, (next) => {
    const properties = process.env.CI ? phoneOnly : lightBuild;
    for (const [key, value] of Object.entries(properties)) setProperty(next.modResults, key, value);
    return next;
  });
};
