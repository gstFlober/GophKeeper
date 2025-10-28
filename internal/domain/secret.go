package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type SecretType int

const (
	LoginPassword SecretType = iota
	TextData
	BinaryData
	BankCard
)

type Secret struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Type      SecretType `json:"type"`
	Data      []byte     `json:"data"`
	Meta      string     `json:"meta"`
	Version   int        `json:"version"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func NewSecret(id, userID string, secretType SecretType, data []byte, meta string) *Secret {
	now := time.Now()
	return &Secret{
		ID:        id,
		UserID:    userID,
		Type:      secretType,
		Data:      data,
		Meta:      meta,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

type LoginPasswordData struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type BankCardData struct {
	Number      string `json:"number"`
	ExpiryMonth string `json:"expiry_month"`
	ExpiryYear  string `json:"expiry_year"`
	Holder      string `json:"holder"`
	CVV         string `json:"cvv,omitempty"`
}

func (s *Secret) UpdateMetadata(newMeta string) {
	if newMeta != "" {
		s.Meta = newMeta
		s.UpdatedAt = time.Now()
	}
}

func (s *Secret) UpdateData(newData []byte) {
	s.Data = newData
	s.UpdatedAt = time.Now()
	s.Version++
}

func (s *Secret) String() string {
	return fmt.Sprintf("Secret{ID:%s, Type:%v, Meta:%s, Created:%s, Updated:%s}",
		s.ID, s.Type, s.Meta,
		s.CreatedAt.Format("2006-01-02 15:04:05"),
		s.UpdatedAt.Format("2006-01-02 15:04:05"))
}

func (s *Secret) Validate() error {
	if s.UserID == "" {
		return errors.New("user ID cannot be empty")
	}
	if s.Data == nil {
		return errors.New("data cannot be nil")
	}

	if s.Type < LoginPassword || s.Type > BankCard {
		return fmt.Errorf("invalid secret type: %v", s.Type)
	}

	if len(s.Data) == 0 {
		return errors.New("encrypted data cannot be empty")
	}

	return nil
}

func ValidateData(secretType SecretType, data []byte) error {
	if len(data) == 0 {
		return errors.New("data cannot be empty")
	}

	switch secretType {
	case LoginPassword:
		var d LoginPasswordData
		if err := json.Unmarshal(data, &d); err != nil {
			return fmt.Errorf("invalid login/password data: %w", err)
		}
		if d.Login == "" || d.Password == "" {
			return errors.New("login and password cannot be empty")
		}
	case BankCard:
		var d BankCardData
		if err := json.Unmarshal(data, &d); err != nil {
			return fmt.Errorf("invalid bank card data: %w", err)
		}
		if d.Number == "" || d.ExpiryMonth == "" || d.ExpiryYear == "" || d.Holder == "" {
			return errors.New("bank card number, expiry and holder cannot be empty")
		}
	case TextData:
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return fmt.Errorf("invalid text data: %w", err)
		}
	case BinaryData:
	default:
		return fmt.Errorf("unsupported secret type: %v", secretType)
	}
	return nil
}
