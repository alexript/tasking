package state

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
	"github.com/oklog/ulid/v2"
)

const (
	GroupIDPrefix     = "GRP-"
	GroupNameMaxRunes = 100
)

var (
	ErrInvalidGroupID     = errors.New("invalid epic group id")
	ErrInvalidGroupName   = errors.New("invalid epic group name")
	ErrInvalidProjectHash = errors.New("invalid project hash")
	ErrInvalidMembership  = errors.New("invalid epic group membership")
)

type GroupID string

type UserEpicGroup struct {
	ID        GroupID    `json:"id"`
	Name      string     `json:"name"`
	Position  int64      `json:"position"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type EpicGroupMembership struct {
	ProjectHash string     `json:"project_hash"`
	EpicID      domain.ID  `json:"epic_id"`
	GroupID     GroupID    `json:"group_id"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

func NewGroupID(now time.Time) (GroupID, error) {
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidGroupID, err)
	}
	return GroupID(GroupIDPrefix + value.String()), nil
}

func ParseGroupID(value string) (GroupID, error) {
	trimmed, ok := strings.CutPrefix(value, GroupIDPrefix)
	if !ok {
		return "", fmt.Errorf("%w: %q misses prefix %s", ErrInvalidGroupID, value, GroupIDPrefix)
	}
	if _, err := ulid.ParseStrict(trimmed); err != nil {
		return "", fmt.Errorf("%w: %q: %v", ErrInvalidGroupID, value, err)
	}
	return GroupID(value), nil
}

func (g UserEpicGroup) Validate() error {
	if _, err := ParseGroupID(string(g.ID)); err != nil {
		return err
	}
	if err := validateGroupName(g.Name); err != nil {
		return err
	}
	if g.CreatedAt.IsZero() {
		return fmt.Errorf("%w: created_at is required", ErrInvalidGroupName)
	}
	if g.UpdatedAt.Before(g.CreatedAt) {
		return fmt.Errorf("%w: updated_at is before created_at", ErrInvalidGroupName)
	}
	if g.DeletedAt != nil && g.DeletedAt.Before(g.CreatedAt) {
		return fmt.Errorf("%w: deleted_at is before created_at", ErrInvalidGroupName)
	}
	return nil
}

func validateGroupName(name string) error {
	if !utf8.ValidString(name) {
		return fmt.Errorf("%w: name is not valid UTF-8", ErrInvalidGroupName)
	}
	if name == "" || name != strings.TrimSpace(name) {
		return fmt.Errorf("%w: name is empty or has leading or trailing whitespace", ErrInvalidGroupName)
	}
	if strings.ContainsAny(name, "\n\r\t\x00") {
		return fmt.Errorf("%w: name contains line breaks or control separators", ErrInvalidGroupName)
	}
	for _, character := range name {
		if unicode.IsControl(character) {
			return fmt.Errorf("%w: name contains control character %q", ErrInvalidGroupName, character)
		}
	}
	if utf8.RuneCountInString(name) > GroupNameMaxRunes {
		return fmt.Errorf("%w: name exceeds %d runes", ErrInvalidGroupName, GroupNameMaxRunes)
	}
	return nil
}

// ValidateGroupName exposes name validation for service-level checks.
func ValidateGroupName(name string) error {
	return validateGroupName(name)
}

// NormalizeGroupName collapses whitespace runs and trims the name so that
// names differing only in surrounding or repeated spaces compare equal.
func NormalizeGroupName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// GroupKey returns the uniqueness key for group names.
func GroupKey(name string) string {
	return strings.ToLower(NormalizeGroupName(name))
}

func ProjectHash(projectRoot string) string {
	digest := sha256.Sum256([]byte(projectRoot))
	return hex.EncodeToString(digest[:])
}

func (m EpicGroupMembership) Validate() error {
	if err := validateProjectHash(m.ProjectHash); err != nil {
		return err
	}
	kind, ok := domain.IDKind(m.EpicID)
	if !ok {
		return fmt.Errorf("%w: epic id %q is not a tasking entity id", ErrInvalidMembership, m.EpicID)
	}
	if kind != domain.KindEpic {
		return fmt.Errorf("%w: id %q is a %s, only epics can join groups", ErrInvalidMembership, m.EpicID, kind)
	}
	if _, err := ParseGroupID(string(m.GroupID)); err != nil {
		return err
	}
	return nil
}

func validateProjectHash(hash string) error {
	if len(hash) != sha256.Size*2 {
		return fmt.Errorf("%w: %q", ErrInvalidProjectHash, hash)
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return fmt.Errorf("%w: %q: %v", ErrInvalidProjectHash, hash, err)
	}
	return nil
}

// DecodeUserEpicGroup decodes one group record, rejecting duplicate keys,
// unknown fields, and trailing data.
func DecodeUserEpicGroup(data []byte) (UserEpicGroup, error) {
	var group UserEpicGroup
	if err := decodeStrictJSON(data, &group); err != nil {
		return UserEpicGroup{}, fmt.Errorf("decode epic group: %w", err)
	}
	if err := group.Validate(); err != nil {
		return UserEpicGroup{}, err
	}
	return group, nil
}

// DecodeEpicGroupMembership decodes one membership record with the same
// strictness guarantees as DecodeUserEpicGroup.
func DecodeEpicGroupMembership(data []byte) (EpicGroupMembership, error) {
	var membership EpicGroupMembership
	if err := decodeStrictJSON(data, &membership); err != nil {
		return EpicGroupMembership{}, fmt.Errorf("decode epic group membership: %w", err)
	}
	if err := membership.Validate(); err != nil {
		return EpicGroupMembership{}, err
	}
	return membership, nil
}

func decodeStrictJSON(data []byte, target any) error {
	if err := rejectDuplicateJSONKeys(data); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return errors.New("multiple JSON values are not supported")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func rejectDuplicateJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := scanJSONValue(decoder); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return errors.New("multiple JSON values are not supported")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]struct{}{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("JSON object key is not a string")
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate JSON object key %q", key)
			}
			seen[key] = struct{}{}
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}
