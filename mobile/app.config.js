const versionVariable = "MIKO_APP_VERSION";

function versionCodeOf(version) {
  const [major, minor, patch] = version.split(/[.-]/).map(Number);
  if ([major, minor, patch].some((part) => !Number.isInteger(part) || part < 0 || part > 999)) {
    throw new Error(`${versionVariable} must look like 1.2.3, got ${version}.`);
  }
  return major * 1_000_000 + minor * 1_000 + patch;
}

module.exports = ({ config }) => {
  const version = process.env[versionVariable];
  if (!version) return config;
  return {
    ...config,
    version,
    android: { ...config.android, versionCode: versionCodeOf(version) },
  };
};
