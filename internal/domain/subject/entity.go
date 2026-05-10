package subject

import (
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

const maxDisplayNameLength = 512

type Subject struct {
	id          uuid.UUID
	subjectType SubjectType
	displayName string
	category    Category
	externalRef *ExternalRef
	attrs       Attributes
	createdAt   time.Time
	updatedAt   time.Time
}

type Builder struct {
	subjectType SubjectType
	displayName string
	category    Category
	externalRef *ExternalRef
	attrs       Attributes

	id          uuid.UUID
	createdAt   time.Time
	updatedAt   time.Time
	hasExisting bool
}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) WithID(id uuid.UUID) *Builder {
	b.id = id
	b.hasExisting = true
	return b
}

func (b *Builder) WithTimestamps(createdAt, updatedAt time.Time) *Builder {
	b.createdAt = createdAt
	b.updatedAt = updatedAt
	b.hasExisting = true
	return b
}

func (b *Builder) Type(t SubjectType) *Builder {
	b.subjectType = t
	return b
}

func (b *Builder) DisplayName(name string) *Builder {
	b.displayName = name
	return b
}

func (b *Builder) Category(c Category) *Builder {
	b.category = c
	return b
}

func (b *Builder) ExternalRef(ref *ExternalRef) *Builder {
	if ref == nil {
		b.externalRef = nil
		return b
	}
	copied := *ref
	b.externalRef = &copied
	return b
}

func (b *Builder) Attributes(a Attributes) *Builder {
	b.attrs = a
	return b
}

func (b *Builder) Build(now time.Time) (*Subject, error) {
	if b.subjectType == "" {
		return nil, &domain.ValidationError{Message: "type is required"}
	}

	display := sanitizeText(b.displayName)
	if display == "" {
		return nil, &domain.ValidationError{Message: "display_name is required"}
	}
	if len(display) > maxDisplayNameLength {
		return nil, &domain.ValidationError{Message: "display_name must be at most 512 characters"}
	}

	switch b.subjectType {
	case SubjectTypePlace:
		if _, ok := b.attrs.(PlaceAttributes); !ok {
			return nil, &domain.ValidationError{Message: "place subjects require place attributes"}
		}
	case SubjectTypeMedia:
		if _, ok := b.attrs.(MediaAttributes); !ok {
			return nil, &domain.ValidationError{Message: "media subjects require media attributes"}
		}
	default:
		return nil, &domain.ValidationError{Message: "type is invalid"}
	}

	var ext *ExternalRef
	if b.externalRef != nil {
		c := *b.externalRef
		ext = &c
	}

	var id uuid.UUID
	var createdAt, updatedAt time.Time
	if b.hasExisting {
		if b.id == uuid.Nil {
			return nil, &domain.ValidationError{Message: "id is required"}
		}
		id = b.id
		createdAt = b.createdAt
		updatedAt = b.updatedAt
	} else {
		var err error
		id, err = uuid.NewV7()
		if err != nil {
			id = uuid.New()
		}
		createdAt = now
		updatedAt = now
	}

	return &Subject{
		id:          id,
		subjectType: b.subjectType,
		displayName: display,
		category:    b.category,
		externalRef: ext,
		attrs:       b.attrs,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}, nil
}

func (s *Subject) ID() uuid.UUID {
	return s.id
}

func (s *Subject) Type() SubjectType {
	return s.subjectType
}

func (s *Subject) DisplayName() string {
	return s.displayName
}

func (s *Subject) Category() Category {
	return s.category
}

func (s *Subject) ExternalRef() *ExternalRef {
	if s.externalRef == nil {
		return nil
	}
	ref := *s.externalRef
	return &ref
}

func (s *Subject) Attributes() Attributes {
	return s.attrs
}

func (s *Subject) CreatedAt() time.Time {
	return s.createdAt
}

func (s *Subject) UpdatedAt() time.Time {
	return s.updatedAt
}

func (s *Subject) ProviderURL() (string, bool) {
	if s.externalRef == nil {
		return "", false
	}
	url, err := RenderProviderURL(s.subjectType, *s.externalRef, s.attrs)
	if err != nil {
		return "", false
	}
	return url, true
}
