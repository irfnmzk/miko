const uriSchemePrefix = /^[a-z][a-z\d+.-]*:/i;
const rootedPath = /^(?:[a-z]:[\\/]|[\\/])/i;
const relativeFileName = /^[\p{L}\p{M}\p{N}._$+()[\]&',!#%?-]+\.[\p{L}\p{M}\p{N}_-]+$/u;
const extensionlessFileNames: ReadonlySet<string> = new Set([
  "Makefile",
  "makefile",
  "GNUmakefile",
  "Dockerfile",
  "Containerfile",
  "Justfile",
  "justfile",
  "Rakefile",
  "Gemfile",
  "Procfile",
  "Brewfile",
  "Caddyfile",
  "Vagrantfile",
  "Jenkinsfile",
  "Podfile",
  "Fastfile",
  "BUILD",
  "WORKSPACE",
  "LICENSE",
  "LICENCE",
  "COPYING",
  "NOTICE",
  "AUTHORS",
  "CONTRIBUTORS",
  "CHANGELOG",
  "README",
  "CODEOWNERS",
]);

function fileLinkBasename(path: string): string {
  const separatorIndex = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\"));
  return separatorIndex >= 0 ? path.slice(separatorIndex + 1) : path;
}

function escapeLinkLabel(label: string): string {
  return label.replace(/[\\[\]*_~&`<]/g, (character) => {
    if (character === "[") return "&#91;";
    if (character === "]") return "&#93;";
    return `\\${character}`;
  });
}

function encodeLinkDestination(path: string): string {
  return encodeURI(path)
    .replaceAll("(", "%28")
    .replaceAll(")", "%29")
    .replaceAll("&", "%26")
    .replaceAll("#", "%23")
    .replaceAll("?", "%3F")
    .replaceAll("\\", "%5C");
}

function needsDotSlashPrefix(path: string): boolean {
  if (path.length === 0 || rootedPath.test(path)) return false;
  if (uriSchemePrefix.test(path)) return true;
  if (path.includes("/") || extensionlessFileNames.has(path)) return false;
  return !relativeFileName.test(path);
}

export function serializeComposerFileLink(path: string): string {
  const label = escapeLinkLabel(fileLinkBasename(path));
  const destination = encodeLinkDestination(path);
  return `[${label}](${needsDotSlashPrefix(path) ? `./${destination}` : destination})`;
}

export function fileLinkDisplayName(path: string): string {
  return fileLinkBasename(path);
}
