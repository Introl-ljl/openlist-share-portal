package handler

import (
	"fmt"
	"strings"

	"github.com/introl/openlist-ext-web/internal/model"
)

func collectionFormFields(fields model.FormFields) model.FormFields {
	return fields
}

func normalizeCollectionFormFields(fields model.FormFields) (model.FormFields, error) {
	if len(fields) == 0 {
		return nil, nil
	}
	if len(fields) > 12 {
		return nil, fmt.Errorf("at most 12 fields are allowed")
	}

	seen := map[string]bool{}
	normalized := make(model.FormFields, 0, len(fields))
	for i, field := range fields {
		label := strings.TrimSpace(field.Label)
		if label == "" {
			return nil, fmt.Errorf("field label is required")
		}
		if len([]rune(label)) > 40 {
			return nil, fmt.Errorf("field label is too long")
		}

		key := normalizeCollectionFieldKey(field.Key)
		if key == "" {
			key = fmt.Sprintf("field_%d", i+1)
		}
		baseKey := key
		for suffix := 2; seen[key]; suffix++ {
			key = fmt.Sprintf("%s_%d", baseKey, suffix)
		}
		seen[key] = true

		normalized = append(normalized, model.CollectionFormField{
			Key:      key,
			Label:    label,
			Required: field.Required,
		})
	}

	return normalized, nil
}

func normalizeCollectionFieldKey(key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range key {
		valid := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if valid {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}
