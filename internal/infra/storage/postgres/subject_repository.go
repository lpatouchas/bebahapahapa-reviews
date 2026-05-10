package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/storage/postgres/model"
)

type SubjectRepository struct {
	pool *pgxpool.Pool
}

func NewSubjectRepository(pool *pgxpool.Pool) *SubjectRepository {
	return &SubjectRepository{pool: pool}
}

func (r *SubjectRepository) Upsert(ctx context.Context, s *subject.Subject) (*subject.Subject, error) {
	ref := s.ExternalRef()
	if ref == nil {
		return r.insertPlain(ctx, s)
	}
	return r.upsertDedup(ctx, s)
}

func (r *SubjectRepository) insertPlain(ctx context.Context, s *subject.Subject) (*subject.Subject, error) {
	attrsJSON, err := marshalSubjectAttributes(s.Type(), s.Attributes())
	if err != nil {
		return nil, err
	}
	catArg := categoryArg(s.Category())
	rows, err := r.pool.Query(ctx, subjectInsertPlainQuery,
		s.ID(), string(s.Type()), nil, nil, s.DisplayName(), catArg, attrsJSON, s.CreatedAt(), s.UpdatedAt(),
	)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.SubjectRow])
	if err != nil {
		return nil, err
	}
	return rowToSubject(row)
}

func (r *SubjectRepository) upsertDedup(ctx context.Context, s *subject.Subject) (*subject.Subject, error) {
	ref := s.ExternalRef()
	attrsJSON, err := marshalSubjectAttributes(s.Type(), s.Attributes())
	if err != nil {
		return nil, err
	}
	prov := string(ref.Provider())
	ext := ref.ExternalID()
	catArg := categoryArg(s.Category())

	rows, err := r.pool.Query(ctx, subjectInsertOnConflictNothingQuery,
		s.ID(), string(s.Type()), prov, ext, s.DisplayName(), catArg, attrsJSON, s.CreatedAt(), s.UpdatedAt(),
	)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.SubjectRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return r.FindByExternalRef(ctx, s.Type(), *ref)
		}
		return nil, err
	}
	return rowToSubject(row)
}

func (r *SubjectRepository) FindByID(ctx context.Context, id uuid.UUID) (*subject.Subject, error) {
	rows, err := r.pool.Query(ctx, subjectSelectByIDQuery, id)
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.SubjectRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return rowToSubject(row)
}

func (r *SubjectRepository) FindByExternalRef(ctx context.Context, subjectType subject.SubjectType, ref subject.ExternalRef) (*subject.Subject, error) {
	rows, err := r.pool.Query(ctx, subjectSelectByExternalRefQuery, string(subjectType), string(ref.Provider()), ref.ExternalID())
	if err != nil {
		return nil, err
	}
	row, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.SubjectRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return rowToSubject(row)
}

func (r *SubjectRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*subject.Subject, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]*subject.Subject{}, nil
	}
	rows, err := r.pool.Query(ctx, subjectSelectByIDsQuery, ids)
	if err != nil {
		return nil, err
	}
	listRows, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.SubjectRow])
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]*subject.Subject, len(listRows))
	for _, row := range listRows {
		s, err := rowToSubject(row)
		if err != nil {
			return nil, err
		}
		out[s.ID()] = s
	}
	return out, nil
}

func categoryArg(c subject.Category) any {
	if c.String() == "" {
		return nil
	}
	return c.String()
}

func marshalSubjectAttributes(t subject.SubjectType, attrs subject.Attributes) ([]byte, error) {
	switch t {
	case subject.SubjectTypePlace:
		pa, ok := attrs.(subject.PlaceAttributes)
		if !ok {
			return nil, fmt.Errorf("expected place attributes for type %q", t)
		}
		payload := map[string]any{}
		if lat := pa.Latitude(); lat != nil {
			payload["latitude"] = *lat
		}
		if lng := pa.Longitude(); lng != nil {
			payload["longitude"] = *lng
		}
		if addr := pa.Address(); addr != "" {
			payload["address"] = addr
		}
		return json.Marshal(payload)
	case subject.SubjectTypeMedia:
		ma, ok := attrs.(subject.MediaAttributes)
		if !ok {
			return nil, fmt.Errorf("expected media attributes for type %q", t)
		}
		payload := map[string]any{}
		if y := ma.Year(); y != nil {
			payload["year"] = *y
		}
		return json.Marshal(payload)
	default:
		return nil, fmt.Errorf("unknown subject type %q", t)
	}
}

func unmarshalSubjectAttributes(t subject.SubjectType, raw []byte) (subject.Attributes, error) {
	if len(raw) == 0 || string(raw) == "null" {
		switch t {
		case subject.SubjectTypePlace:
			return subject.NewPlaceAttributes(nil, nil, "")
		case subject.SubjectTypeMedia:
			return subject.NewMediaAttributes(nil)
		default:
			return nil, fmt.Errorf("unknown subject type %q", t)
		}
	}
	switch t {
	case subject.SubjectTypePlace:
		var payload struct {
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
			Address   string   `json:"address"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return subject.PlaceAttributes{}, err
		}
		return subject.NewPlaceAttributes(payload.Latitude, payload.Longitude, payload.Address)
	case subject.SubjectTypeMedia:
		var payload struct {
			Year *int `json:"year"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return subject.MediaAttributes{}, err
		}
		return subject.NewMediaAttributes(payload.Year)
	default:
		return nil, fmt.Errorf("unknown subject type %q", t)
	}
}

func rowToSubject(row *model.SubjectRow) (*subject.Subject, error) {
	subjectType, err := subject.NewType(row.Type)
	if err != nil {
		return nil, err
	}

	catStr := ""
	if row.Category.Valid {
		catStr = row.Category.String
	}
	cat, err := subject.NewCategory(catStr)
	if err != nil {
		return nil, err
	}

	attrs, err := unmarshalSubjectAttributes(subjectType, row.Attributes)
	if err != nil {
		return nil, err
	}

	b := subject.NewBuilder().
		WithID(row.ID).
		WithTimestamps(row.CreatedAt, row.UpdatedAt).
		Type(subjectType).
		DisplayName(row.DisplayName).
		Category(cat).
		Attributes(attrs)

	if row.Provider.Valid && row.ExternalID.Valid && row.Provider.String != "" && row.ExternalID.String != "" {
		ref, err := subject.NewExternalRef(subjectType, row.Provider.String, row.ExternalID.String)
		if err != nil {
			return nil, err
		}
		b = b.ExternalRef(&ref)
	}

	return b.Build(row.UpdatedAt)
}
