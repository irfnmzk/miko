package thread

import (
	"reflect"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestTheFolderKeepsOnlyPagesShownFromInsideIt(t *testing.T) {
	items := []api.Item{
		{Kind: api.ItemMessage, Role: "assistant", Text: "Done.\n::miko-page{file=\"threads/t1/report.html\" title=\"Report\"}\n::miko-page{file=\"chart.svg\"}"},
		{Kind: api.ItemMessage, Role: "assistant", Text: "::miko-page{file=\"threads/t2/other.html\"}\n::miko-page{file=\"../secret.html\"}\n::miko-page{file=\"threads/t1/report.html\"}"},
		{Kind: api.ItemMessage, Role: "user", Text: "::miko-page{file=\"typed.html\"}"},
	}

	files := pagesOfFolder(items, "t1")

	if !reflect.DeepEqual(files, []string{"report.html", "chart.svg"}) {
		t.Fatalf("unexpected pages %v", files)
	}
}
