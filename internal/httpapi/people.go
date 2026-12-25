package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// PersonStore is what the person endpoints need from storage.
type PersonStore interface {
	CreatePerson(ctx context.Context, in domain.PersonInput, now time.Time) (domain.Person, error)
	ListPeople(ctx context.Context) ([]domain.Person, error)
	GetPerson(ctx context.Context, id int64) (domain.Person, error)
	UpdatePerson(ctx context.Context, id int64, in domain.PersonInput, now time.Time) (domain.Person, error)
	DeletePerson(ctx context.Context, id int64) error
}

func (a *api) ListPeople(ctx context.Context, _ oapi.ListPeopleRequestObject) (oapi.ListPeopleResponseObject, error) {
	people, err := a.store.ListPeople(ctx)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}

	resp := make(oapi.ListPeople200JSONResponse, 0, len(people))
	for _, p := range people {
		resp = append(resp, personToAPI(p))
	}

	return resp, nil
}

func (a *api) CreatePerson(ctx context.Context, req oapi.CreatePersonRequestObject) (oapi.CreatePersonResponseObject, error) {
	in, err := personInputFromAPI(*req.Body).Validate()

	var p domain.Person
	if err == nil {
		p, err = a.store.CreatePerson(ctx, in, a.now())
	}

	// Validation and the store both report invalid fields, the store for an unknown company
	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.CreatePerson422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if errors.Is(err, domain.ErrPersonExists) {
		return oapi.CreatePerson409ApplicationProblemPlusJSONResponse{
			Code:  "person_exists",
			Title: "A person with this email or LinkedIn URL already exists",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create person: %w", err)
	}

	return oapi.CreatePerson201JSONResponse(personToAPI(p)), nil
}

func (a *api) GetPerson(ctx context.Context, req oapi.GetPersonRequestObject) (oapi.GetPersonResponseObject, error) {
	p, err := a.store.GetPerson(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.GetPerson404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The person does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get person: %w", err)
	}

	return oapi.GetPerson200JSONResponse(personToAPI(p)), nil
}

func (a *api) UpdatePerson(ctx context.Context, req oapi.UpdatePersonRequestObject) (oapi.UpdatePersonResponseObject, error) {
	in, err := personInputFromAPI(*req.Body).Validate()

	var p domain.Person
	if err == nil {
		p, err = a.store.UpdatePerson(ctx, req.Id, in, a.now())
	}

	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.UpdatePerson422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.UpdatePerson404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The person does not exist",
		}, nil
	}
	if errors.Is(err, domain.ErrPersonExists) {
		return oapi.UpdatePerson409ApplicationProblemPlusJSONResponse{
			Code:  "person_exists",
			Title: "A person with this email or LinkedIn URL already exists",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update person: %w", err)
	}

	return oapi.UpdatePerson200JSONResponse(personToAPI(p)), nil
}

func (a *api) DeletePerson(ctx context.Context, req oapi.DeletePersonRequestObject) (oapi.DeletePersonResponseObject, error) {
	err := a.store.DeletePerson(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.DeletePerson404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The person does not exist",
		}, nil
	}
	if errors.Is(err, domain.ErrPersonInUse) {
		return oapi.DeletePerson409ApplicationProblemPlusJSONResponse{
			Code:  "person_in_use",
			Title: "The person referred an application",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delete person: %w", err)
	}

	return oapi.DeletePerson204Response{}, nil
}

func personInputFromAPI(in oapi.PersonInput) domain.PersonInput {
	return domain.PersonInput{
		Name:        in.Name,
		CompanyID:   in.CompanyId,
		Email:       valueOrEmpty(in.Email),
		Phone:       valueOrEmpty(in.Phone),
		LinkedInURL: valueOrEmpty(in.LinkedinUrl),
		Notes:       valueOrEmpty(in.Notes),
		IsReferrer:  valueOrEmpty(in.IsReferrer),
	}
}

func personToAPI(p domain.Person) oapi.Person {
	out := oapi.Person{
		Id:          p.ID,
		Name:        p.Name,
		Email:       nilIfEmpty(p.Email),
		Phone:       nilIfEmpty(p.Phone),
		LinkedinUrl: nilIfEmpty(p.LinkedInURL),
		Notes:       nilIfEmpty(p.Notes),
		IsReferrer:  p.IsReferrer,
		CreatedAt:   p.CreatedAt,
	}
	if p.Company != nil {
		out.Company = &oapi.CompanyRef{Id: p.Company.ID, Name: p.Company.Name}
	}

	return out
}

// valueOrEmpty returns the value p points to, or the zero value if p is nil.
func valueOrEmpty[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}

	return *p
}

// nilIfEmpty returns a pointer to s, or nil if s is empty.
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
