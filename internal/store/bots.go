package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Bot struct {
	ID           string
	OwnerID      string
	Name         string
	PictureShape string
	PictureColor string
	PictureEyes  string
	PictureMouth string
	Label        string
	SessionID    string
	Pinned       bool
	Hidden       bool
	SectionID    string
	ArchivedAt   time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Job struct {
	BotID     string
	Version   int
	Text      string
	Source    string
	CreatedAt time.Time
}

const botColumns = `id, owner_id, name, picture_shape, picture_color, picture_eyes, picture_mouth, label, session_id, pinned, hidden, section_id, archived_at, created_at, updated_at`

func (store *Store) CreateBot(ctx context.Context, bot Bot) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bots (`+botColumns+`, computer_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '')`,
		bot.ID, bot.OwnerID, bot.Name, bot.PictureShape, bot.PictureColor, bot.PictureEyes, bot.PictureMouth, bot.Label, bot.SessionID, bot.Pinned, bot.Hidden, bot.SectionID,
		optionalTime(bot.ArchivedAt), formatTime(bot.CreatedAt), formatTime(bot.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create bot: %w", err)
	}
	if _, err := store.database.ExecContext(ctx, `UPDATE sessions SET bot_id = ? WHERE id = ?`, bot.ID, bot.SessionID); err != nil {
		return fmt.Errorf("link bot session: %w", err)
	}
	return nil
}

func (store *Store) Bot(ctx context.Context, id string) (Bot, error) {
	bot, err := scanBot(store.database.QueryRowContext(ctx, `SELECT `+botColumns+` FROM bots WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Bot{}, ErrNotFound
	}
	return bot, err
}

func (store *Store) EverHadBots(ctx context.Context) (bool, error) {
	var count int
	if err := store.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM bots`).Scan(&count); err != nil {
		return false, fmt.Errorf("count bots: %w", err)
	}
	return count > 0, nil
}

func (store *Store) Bots(ctx context.Context) ([]Bot, error) {
	return store.queryBots(ctx, `SELECT `+botColumns+` FROM bots WHERE archived_at = '' ORDER BY created_at`)
}

func (store *Store) BotsOf(ctx context.Context, ownerID string) ([]Bot, error) {
	return store.queryBots(ctx, `SELECT `+botColumns+` FROM bots WHERE archived_at = '' AND owner_id = ? ORDER BY created_at`, ownerID)
}

func (store *Store) BotsVisibleTo(ctx context.Context, memberID string) ([]Bot, error) {
	return store.queryBots(ctx,
		`SELECT `+botColumns+` FROM bots WHERE archived_at = '' AND (owner_id = ? OR id IN (
			SELECT bot_shares.bot_id FROM bot_shares
			WHERE bot_shares.member_id = ? OR bot_shares.member_id = ?
			UNION
			SELECT group_members.bot_id FROM group_members
			JOIN group_people ON group_people.group_id = group_members.group_id
			WHERE group_people.member_id = ?
		)) ORDER BY created_at`, memberID, memberID, ShareEveryone, memberID)
}

func (store *Store) EverHadBotsOf(ctx context.Context, ownerID string) (bool, error) {
	var count int
	if err := store.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM bots WHERE owner_id = ?`, ownerID).Scan(&count); err != nil {
		return false, fmt.Errorf("count bots: %w", err)
	}
	return count > 0, nil
}

func (store *Store) queryBots(ctx context.Context, query string, arguments ...any) ([]Bot, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list bots: %w", err)
	}
	defer rows.Close()
	bots := []Bot{}
	for rows.Next() {
		bot, err := scanBot(rows)
		if err != nil {
			return nil, fmt.Errorf("read bot row: %w", err)
		}
		bots = append(bots, bot)
	}
	return bots, rows.Err()
}

func (store *Store) UpdateBot(ctx context.Context, bot Bot) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE bots SET name = ?, picture_shape = ?, picture_color = ?, picture_eyes = ?, picture_mouth = ?, label = ?, pinned = ?, hidden = ?, section_id = ?, archived_at = ?, updated_at = ? WHERE id = ?`,
		bot.Name, bot.PictureShape, bot.PictureColor, bot.PictureEyes, bot.PictureMouth, bot.Label, bot.Pinned, bot.Hidden, bot.SectionID, optionalTime(bot.ArchivedAt), formatTime(bot.UpdatedAt), bot.ID,
	)
	if err != nil {
		return fmt.Errorf("update bot %s: %w", bot.ID, err)
	}
	return requireChange(result)
}

func (store *Store) AddJob(ctx context.Context, job Job) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_jobs (bot_id, version, text, source, created_at) VALUES (?, ?, ?, ?, ?)`,
		job.BotID, job.Version, job.Text, job.Source, formatTime(job.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("add job version: %w", err)
	}
	return nil
}

func (store *Store) Jobs(ctx context.Context, botID string) ([]Job, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT bot_id, version, text, source, created_at FROM bot_jobs WHERE bot_id = ? ORDER BY version`, botID)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()
	jobs := []Job{}
	for rows.Next() {
		var job Job
		var createdAt string
		if err := rows.Scan(&job.BotID, &job.Version, &job.Text, &job.Source, &createdAt); err != nil {
			return nil, fmt.Errorf("read job row: %w", err)
		}
		job.CreatedAt = parseTime(createdAt)
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (store *Store) CurrentJob(ctx context.Context, botID string) (Job, error) {
	jobs, err := store.Jobs(ctx, botID)
	if err != nil || len(jobs) == 0 {
		return Job{BotID: botID}, err
	}
	return jobs[len(jobs)-1], nil
}

func scanBot(row rowScanner) (Bot, error) {
	var bot Bot
	var archivedAt, createdAt, updatedAt string
	err := row.Scan(&bot.ID, &bot.OwnerID, &bot.Name, &bot.PictureShape, &bot.PictureColor, &bot.PictureEyes, &bot.PictureMouth, &bot.Label, &bot.SessionID, &bot.Pinned, &bot.Hidden, &bot.SectionID, &archivedAt, &createdAt, &updatedAt)
	if err != nil {
		return Bot{}, err
	}
	if archivedAt != "" {
		bot.ArchivedAt = parseTime(archivedAt)
	}
	bot.CreatedAt = parseTime(createdAt)
	bot.UpdatedAt = parseTime(updatedAt)
	return bot, nil
}

func optionalTime(moment time.Time) string {
	if moment.IsZero() {
		return ""
	}
	return formatTime(moment)
}

func requireChange(result sql.Result) error {
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}
