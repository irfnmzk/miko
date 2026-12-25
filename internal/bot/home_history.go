package bot

import (
	"context"
	"log"

	"github.com/irfnmzk/miko/internal/computer"
)

const windowsHistoryCommand = `if (-not (Get-Command git -ErrorAction SilentlyContinue)) { exit 0 }
if (-not (Test-Path -LiteralPath .miko-history)) { git init -q --bare .miko-history; if ($LASTEXITCODE) { exit $LASTEXITCODE } }
[IO.File]::WriteAllText((Join-Path (Get-Location) '.miko-history\info\exclude'), "/*" + [char]10 + "!/skills/" + [char]10)
function Invoke-MikoHistory { git --git-dir=.miko-history --work-tree=. -c user.name=miko -c user.email=miko@localhost @args }
Invoke-MikoHistory add -A
if ($LASTEXITCODE) { exit $LASTEXITCODE }
Invoke-MikoHistory diff --cached --quiet 2>$null
if ($LASTEXITCODE -ne 0) { Invoke-MikoHistory commit -q -m 'after a turn'; exit $LASTEXITCODE }
exit 0`

const historyCommand = `set -e
[ -d .miko-history ] || git init -q --bare .miko-history
printf '/*\n!/skills/\n' > .miko-history/info/exclude
history() { git --git-dir=.miko-history --work-tree=. -c user.name=miko -c user.email=miko@localhost "$@"; }
history add -A
if ! history diff --cached --quiet 2>/dev/null; then history commit -q -m "after a turn"; fi`

func (service *Service) finishInHome(ctx context.Context, botID string) {
	service.recordHistory(ctx, botID)
	service.checkUnsaved(ctx, botID)
}

func (service *Service) recordHistory(ctx context.Context, botID string) {
	if service.options.Machine == nil {
		return
	}
	if _, err := service.runInHome(ctx, botID, historyCommand, windowsHistoryCommand); err != nil && !computer.IsOffline(err) {
		log.Printf("record history for bot %s: %v", botID, err)
	}
}
