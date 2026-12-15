package bot

import (
	"context"
	"log"
)

const historyCommand = `set -e
if [ ! -d .miko-history ]; then
  git init -q --bare .miko-history
  printf '/*\n!/SOUL.md\n!/MEMORY.md\n!/USER.md\n!/skills/\n' > .miko-history/info/exclude
fi
history() { git --git-dir=.miko-history --work-tree=. -c user.name=miko -c user.email=miko@localhost "$@"; }
history add -A
if ! history diff --cached --quiet 2>/dev/null; then history commit -q -m "after a turn"; fi`

func (service *Service) recordHistory(ctx context.Context, botID string) {
	if service.options.Machine == nil {
		return
	}
	if _, err := service.runInHome(ctx, botID, historyCommand); err != nil {
		log.Printf("record history for bot %s: %v", botID, err)
	}
}
