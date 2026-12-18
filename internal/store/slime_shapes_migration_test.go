package store

import (
	"context"
	"testing"
	"time"
)

func TestOldMascotShapesMoveToSlimeShapesAndKeepTheRestOfThePicture(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	old := map[string]string{"a": "circle", "b": "squircle", "c": "hex", "d": "shield", "e": "flower", "f": "unknown"}
	for id, shape := range old {
		store.CreateSession(ctx, Session{ID: "chat-" + id, Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
		store.CreateBot(ctx, Bot{ID: id, OwnerID: "owner", Name: id, PictureShape: shape, PictureEyes: "specs", PictureMouth: "cat", PictureColor: "lime", SessionID: "chat-" + id, CreatedAt: moment, UpdatedAt: moment})
	}

	store.database.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name = 'migrations/045_slime_shapes.sql'`)
	if err := store.migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	want := map[string]string{"a": "mochi", "b": "cat", "c": "crown", "d": "ghost", "e": "sprout", "f": "mochi"}
	for id, shape := range want {
		bot, err := store.Bot(ctx, id)
		if err != nil || bot.PictureShape != shape || bot.PictureEyes != "specs" || bot.PictureMouth != "cat" || bot.PictureColor != "lime" {
			t.Fatalf("%s: expected %s with its eyes, mouth and colour kept, got %+v, %v", id, shape, bot, err)
		}
	}
}
