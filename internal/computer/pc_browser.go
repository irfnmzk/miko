package computer

import (
	"fmt"
	"hash/fnv"
	"runtime"
	"strings"
)

const (
	pcBrowserVersion   = "0.45.0"
	pcBrowserDownloads = "https://github.com/vercel-labs/agent-browser/releases/download/v" + pcBrowserVersion + "/"
	pcBrowserFirstPort = 9300
	pcBrowserPorts     = 600
	windowsBrowserFile = "agent-browser-win32-x64.exe"
	windowsBrowserSum  = "191a4a04bed6fbecc0260eb0fe73f1ab3779a9595bb74e414606b4f57a0ff120"
)

const unixBrowserFunction = `browser() {
  local tools=%[1]s profile=%[2]s port=%[3]d mode=%[5]s
  local agent="$tools/agent-browser"
  if [ ! -x "$agent" ]; then
    local file sum
    case "$(uname -s)-$(uname -m)" in
      Linux-x86_64) file=agent-browser-linux-x64 sum=5eff2baaabb337ec728e4571ccfb228ad1fb6babce529fcaf7a6062fcdec6087 ;;
      Linux-aarch64) file=agent-browser-linux-arm64 sum=dcdab91ae7ce8ee3bd6a189e3e5ce41b8f713e4b07c25cb18506b984960cd224 ;;
      Darwin-arm64) file=agent-browser-darwin-arm64 sum=bdd665cddefcc61488e0ffe383d7aee33d47b7a6b5b36dc75ae10d1e827826f7 ;;
      Darwin-x86_64) file=agent-browser-darwin-x64 sum=4696167af4c90394c1cd1da78d461f39bd074d3e0d686ac57cf67b29e28b2171 ;;
      *) echo "browser: miko has no browser driver for this system" >&2; return 2 ;;
    esac
    mkdir -p "$tools" && curl -fsSL -o "$agent.download" %[4]s"$file" || return 1
    local got
    if command -v sha256sum >/dev/null 2>&1; then got=$(sha256sum "$agent.download"); else got=$(shasum -a 256 "$agent.download"); fi
    if [ "${got%%%% *}" != "$sum" ]; then rm -f "$agent.download"; echo "browser: the download didn't match its checksum" >&2; return 1; fi
    chmod 0755 "$agent.download" && mv "$agent.download" "$agent"
  fi
  if ! curl -fs "http://127.0.0.1:$port/json/version" >/dev/null 2>&1; then
    local chrome="" candidate
    for candidate in google-chrome google-chrome-stable chromium chromium-browser microsoft-edge "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"; do
      if command -v "$candidate" >/dev/null 2>&1 || [ -x "$candidate" ]; then chrome="$candidate"; break; fi
    done
    if [ -z "$chrome" ]; then echo "browser: install Google Chrome or Chromium on this PC first" >&2; return 2; fi
    local flags=("--user-data-dir=$profile" "--remote-debugging-port=$port" --no-first-run --no-default-browser-check --disable-blink-features=AutomationControlled --disable-backgrounding-occluded-windows --disable-renderer-backgrounding --disable-session-crashed-bubble --hide-crash-restore-bubble)
    if [ "$(cat "$mode" 2>/dev/null)" != visible ]; then
      local major platform="X11; Linux x86_64" edge=""
      major=$("$chrome" --version 2>/dev/null | grep -oE '[0-9]+' | head -1)
      if [ "$(uname -s)" = Darwin ]; then platform="Macintosh; Intel Mac OS X 10_15_7"; fi
      case "$chrome" in *edge*) edge=" Edg/${major:-0}.0.0.0" ;; esac
      flags+=(--headless=new --window-size=1280,800 "--user-agent=Mozilla/5.0 ($platform) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/${major:-0}.0.0.0 Safari/537.36$edge")
    fi
    if command -v setsid >/dev/null 2>&1; then setsid -f "$chrome" "${flags[@]}" >/dev/null 2>&1; else nohup "$chrome" "${flags[@]}" >/dev/null 2>&1 & fi
    for _ in $(seq 1 50); do curl -fs "http://127.0.0.1:$port/json/version" >/dev/null 2>&1 && break; sleep 0.2; done
  fi
  if [ "${1:-}" = --miko-start ]; then return 0; fi
  if [ -z "${MIKO_BOT_ID:-}" ]; then echo "browser: run it from your home folder" >&2; return 2; fi
  AGENT_BROWSER_NO_VERSION_CHECK=1 "$agent" --cdp "$port" --session "$MIKO_BOT_ID" "$@"
}
`

const windowsBrowserFunction = `function browser {
  $tools = %[1]s; $profileFolder = %[2]s; $port = %[3]d; $mode = %[6]s
  $agent = Join-Path $tools 'agent-browser.exe'
  if (-not (Test-Path $agent)) {
    New-Item -ItemType Directory -Force -Path $tools | Out-Null
    $download = "$agent.download"
    Invoke-WebRequest -UseBasicParsing -Uri %[4]s -OutFile $download
    if ((Get-FileHash -Algorithm SHA256 $download).Hash.ToLower() -ne %[5]s) { Remove-Item $download; Write-Error 'browser: the download did not match its checksum'; return }
    Move-Item -Force $download $agent
  }
  $ready = $false
  try { Invoke-WebRequest -UseBasicParsing -TimeoutSec 1 "http://127.0.0.1:$port/json/version" | Out-Null; $ready = $true } catch {}
  if (-not $ready) {
    $chrome = @("$env:ProgramFiles\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe", "$env:LOCALAPPDATA\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe", "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
    if (-not $chrome) { Write-Error 'browser: install Google Chrome or Microsoft Edge on this PC first'; return }
    $flags = @(('--user-data-dir="' + $profileFolder + '"'), "--remote-debugging-port=$port", '--no-first-run', '--no-default-browser-check', '--disable-blink-features=AutomationControlled', '--disable-backgrounding-occluded-windows', '--disable-renderer-backgrounding', '--disable-session-crashed-bubble', '--hide-crash-restore-bubble')
    if ((Get-Content -Raw $mode -ErrorAction SilentlyContinue) -ne 'visible') {
      $major = ((Get-Item $chrome).VersionInfo.ProductVersion -split '\.')[0]
      $userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/$major.0.0.0 Safari/537.36"
      if ($chrome -like '*msedge*') { $userAgent += " Edg/$major.0.0.0" }
      $flags += @('--headless=new', '--window-size=1280,800', ('--user-agent="' + $userAgent + '"'))
    }
    Start-Process -FilePath $chrome -ArgumentList $flags
    for ($i = 0; $i -lt 50; $i++) { try { Invoke-WebRequest -UseBasicParsing -TimeoutSec 1 "http://127.0.0.1:$port/json/version" | Out-Null; break } catch { Start-Sleep -Milliseconds 200 } }
  }
  if ($args.Count -gt 0 -and $args[0] -eq '--miko-start') { return }
  if (-not $env:MIKO_BOT_ID) { Write-Error 'browser: run it from your home folder'; return }
  $env:AGENT_BROWSER_NO_VERSION_CHECK = '1'
  & $agent --cdp $port --session $env:MIKO_BOT_ID @args
}
`

func (computer *Computer) pcSystem() string {
	if computer.options.SSH != nil && computer.options.PCSystem != "" {
		return computer.options.PCSystem
	}
	if computer.options.SSH != nil {
		return "linux"
	}
	return runtime.GOOS
}

func (computer *Computer) withPCBrowser(line string) string {
	if !strings.Contains(line, "browser") {
		return line
	}
	folder := pcWorkspaceFolder(computer.options.PCRoot)
	tools := joinOnPC(folder, "tools")
	profile := joinOnPC(folder, "browser")
	mode := computer.pcBrowserModeFile()
	port := pcBrowserPort(computer.options.PCRoot)
	if computer.pcSystem() == "windows" {
		return fmt.Sprintf(windowsBrowserFunction, powerShellQuote(tools), powerShellQuote(profile), port, powerShellQuote(pcBrowserDownloads+windowsBrowserFile), powerShellQuote(windowsBrowserSum), powerShellQuote(mode)) + line
	}
	return fmt.Sprintf(unixBrowserFunction, shellQuote(tools), shellQuote(profile), port, shellQuote(pcBrowserDownloads), shellQuote(mode)) + line
}

func pcWorkspaceFolder(root string) string {
	trimmed := strings.TrimRight(root, `/\`)
	return strings.TrimRight(strings.TrimSuffix(trimmed, "bots"), `/\`)
}

func pcBrowserPort(root string) int {
	digest := fnv.New32a()
	digest.Write([]byte(root))
	return pcBrowserFirstPort + int(digest.Sum32()%pcBrowserPorts)
}

func (computer *Computer) pcBrowserModeFile() string {
	return joinOnPC(pcWorkspaceFolder(computer.options.PCRoot), "browser-window")
}
