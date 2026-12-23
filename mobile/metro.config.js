const path = require("node:path");
const { getDefaultConfig } = require("expo/metro-config");
const { withUniwindConfig } = require("uniwind/metro");

const config = getDefaultConfig(__dirname);
const sharedApi = path.resolve(__dirname, "../web/src");

config.watchFolders = [...(config.watchFolders ?? []), sharedApi];
config.resolver.nodeModulesPaths = [path.resolve(__dirname, "node_modules")];

module.exports = withUniwindConfig(config, {
  cssEntryFile: "./global.css",
  polyfills: { rem: 14 },
});
