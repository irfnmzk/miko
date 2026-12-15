package section

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const maxNameLength = 40

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	Publisher Publisher
	Now       func() time.Time
}

type Service struct {
	options Options
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
}

func (service *Service) List(ctx context.Context) ([]api.Section, error) {
	records, err := service.options.Store.Sections(ctx)
	if err != nil {
		return nil, err
	}
	sections := make([]api.Section, 0, len(records))
	for _, record := range records {
		sections = append(sections, toAPI(record))
	}
	return sections, nil
}

func (service *Service) Create(ctx context.Context, request api.CreateSectionRequest) (api.Section, error) {
	name, err := checkName(request.Name)
	if err != nil {
		return api.Section{}, err
	}
	record := store.Section{ID: newID(), Name: name, CreatedAt: service.options.Now()}
	if err := service.options.Store.CreateSection(ctx, record); err != nil {
		return api.Section{}, err
	}
	service.publish(ctx)
	return toAPI(record), nil
}

func (service *Service) Rename(ctx context.Context, id string, request api.UpdateSectionRequest) (api.Section, error) {
	name, err := checkName(request.Name)
	if err != nil {
		return api.Section{}, err
	}
	if err := service.options.Store.RenameSection(ctx, id, name); err != nil {
		return api.Section{}, err
	}
	record, err := service.options.Store.Section(ctx, id)
	if err != nil {
		return api.Section{}, err
	}
	service.publish(ctx)
	return toAPI(record), nil
}

func (service *Service) Delete(ctx context.Context, id string) error {
	if err := service.options.Store.DeleteSection(ctx, id); err != nil {
		return err
	}
	service.publish(ctx)
	return nil
}

func (service *Service) publish(ctx context.Context) {
	sections, err := service.List(ctx)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventSectionsChanged, Sections: sections})
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", problem.New("Give the section a name.")
	}
	if len([]rune(name)) > maxNameLength {
		return "", problem.New("Keep the section name under 40 characters.")
	}
	return name, nil
}

func toAPI(record store.Section) api.Section {
	return api.Section{ID: record.ID, Name: record.Name, CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano)}
}

func newID() string {
	buffer := make([]byte, 8)
	rand.Read(buffer)
	return hex.EncodeToString(buffer)
}
