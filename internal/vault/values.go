package vault

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type opened struct {
	record store.Secret
	fields []api.SecretField
	values map[string]string
}

func (service *Service) seal(values map[string]string) ([]byte, error) {
	plain, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode secret values: %w", err)
	}
	return service.options.Sealer.Seal(plain)
}

func (service *Service) open(record store.Secret) (opened, error) {
	plain, err := service.options.Sealer.Open(record.Ciphertext)
	if err != nil {
		return opened{}, err
	}
	values := map[string]string{}
	if err := json.Unmarshal(plain, &values); err != nil {
		return opened{}, fmt.Errorf("read secret values: %w", err)
	}
	return opened{record: record, fields: fieldsOf(record), values: values}, nil
}

func fieldsOf(record store.Secret) []api.SecretField {
	fields := []api.SecretField{}
	json.Unmarshal([]byte(record.Fields), &fields)
	return fields
}

func encodeFields(fields []api.SecretField) string {
	encoded, _ := json.Marshal(fields)
	return string(encoded)
}

func toAPISecret(record store.Secret) api.Secret {
	return api.Secret{
		ID:         record.ID,
		Name:       record.Name,
		Kind:       kindOf(fieldsOf(record)),
		Site:       record.Site,
		Fields:     fieldsOf(record),
		LastUsedAt: optionalTime(record.LastUsedAt),
		LastUsedBy: record.LastUsedBy,
		CreatedAt:  record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:  record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func toAPIUse(use store.SecretUse) api.SecretUse {
	return api.SecretUse{
		ID:         use.ID,
		SecretName: use.SecretName,
		BotID:      use.BotID,
		Kind:       api.SecretUseKind(use.Kind),
		Approval:   api.SecretApproval(use.Approval),
		CreatedAt:  use.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func optionalTime(moment time.Time) string {
	if moment.IsZero() {
		return ""
	}
	return moment.UTC().Format(time.RFC3339Nano)
}
