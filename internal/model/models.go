package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ShareLink struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	Code          string     `gorm:"uniqueIndex;size:64;not null" json:"code"`
	Path          string     `gorm:"not null" json:"path"`
	SelectedItems StringList `gorm:"type:text" json:"selected_items,omitempty"`
	PasswordHash  string     `gorm:"size:255" json:"-"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	Enabled       bool       `gorm:"default:true" json:"enabled"`
	DownloadCount int64      `gorm:"default:0" json:"download_count"`
	VisitCount    int64      `gorm:"default:0" json:"visit_count"`
	MaxVisitCount *int64     `gorm:"default:null" json:"max_visit_count,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type CollectionLink struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Code        string     `gorm:"uniqueIndex;size:64;not null" json:"code"`
	TargetPath  string     `gorm:"not null" json:"target_path"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	FormFields  FormFields `gorm:"type:text" json:"form_fields,omitempty"`
	MaxFileSize int64      `gorm:"default:0" json:"max_file_size"`
	AllowFolder bool       `gorm:"default:false" json:"allow_folder"`
	Enabled     bool       `gorm:"default:true" json:"enabled"`
	CreatedAt   time.Time  `json:"created_at"`
}

type CollectionFormField struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
}

type FormFields []CollectionFormField

func (f FormFields) Value() (driver.Value, error) {
	if len(f) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (f *FormFields) Scan(value interface{}) error {
	if value == nil {
		*f = nil
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported FormFields value type %T", value)
	}

	if len(data) == 0 {
		*f = nil
		return nil
	}
	return json.Unmarshal(data, f)
}

type FormData map[string]string

func (d FormData) Value() (driver.Value, error) {
	if len(d) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (d *FormData) Scan(value interface{}) error {
	if value == nil {
		*d = nil
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported FormData value type %T", value)
	}

	if len(data) == 0 {
		*d = nil
		return nil
	}
	return json.Unmarshal(data, d)
}

type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringList) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported StringList value type %T", value)
	}

	if len(data) == 0 {
		*s = nil
		return nil
	}
	if strings.TrimSpace(string(data)) == "" {
		*s = nil
		return nil
	}
	return json.Unmarshal(data, s)
}

type Submission struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CollectionLinkID uint      `gorm:"index;not null" json:"collection_link_id"`
	SubmitterName    string    `gorm:"size:255;not null" json:"submitter_name"`
	SubmitterID      string    `gorm:"size:255;not null" json:"submitter_id"`
	FormData         FormData  `gorm:"type:text" json:"form_data,omitempty"`
	FileName         string    `gorm:"size:255;not null" json:"file_name"`
	FileSize         int64     `json:"file_size"`
	SubmittedAt      time.Time `json:"submitted_at"`
}
