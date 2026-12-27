package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// ApplicationStore is what the application endpoints need from storage.
type ApplicationStore interface {
	CreateApplication(ctx context.Context, in domain.ApplicationInput, now time.Time) (domain.Application, error)
	ListApplications(ctx context.Context) ([]domain.Application, error)
	UpdateApplication(ctx context.Context, id int64, u domain.ApplicationUpdate, now time.Time) (domain.Application, error)
	DeleteApplication(ctx context.Context, id int64) error
}

func (a *api) ListApplications(ctx context.Context, _ oapi.ListApplicationsRequestObject) (oapi.ListApplicationsResponseObject, error) {
	apps, err := a.store.ListApplications(ctx)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}

	resp := make(oapi.ListApplications200JSONResponse, 0, len(apps))
	for _, app := range apps {
		resp = append(resp, applicationToAPI(app))
	}

	return resp, nil
}

func (a *api) CreateApplication(ctx context.Context, req oapi.CreateApplicationRequestObject) (oapi.CreateApplicationResponseObject, error) {
	// The database stores whole seconds, so the response does too
	now := a.now().UTC().Truncate(time.Second)

	var links []string
	if req.Body.Postings != nil {
		for _, p := range *req.Body.Postings {
			links = append(links, p.Url)
		}
	}

	in, err := domain.ApplicationInput{
		CompanyID:   req.Body.CompanyId,
		Role:        req.Body.Role,
		Status:      domain.Status(req.Body.Status),
		AppliedAt:   req.Body.AppliedAt,
		ReferredBy:  req.Body.ReferredBy,
		Notes:       valueOrEmpty(req.Body.Notes),
		PostingURLs: links,
	}.Validate(now)

	var app domain.Application
	if err == nil {
		app, err = a.store.CreateApplication(ctx, in, now)
	}

	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.CreateApplication422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
	}

	return oapi.CreateApplication201JSONResponse(applicationToAPI(app)), nil
}

func (a *api) UpdateApplication(ctx context.Context, req oapi.UpdateApplicationRequestObject) (oapi.UpdateApplicationResponseObject, error) {
	// The database stores whole seconds, so the response does too
	now := a.now().UTC().Truncate(time.Second)

	u, err := applicationUpdateFromAPI(*req.Body)

	var app domain.Application
	if err == nil {
		app, err = a.store.UpdateApplication(ctx, req.Id, u, now)
	}

	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.UpdateApplication422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.UpdateApplication404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The application does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update application: %w", err)
	}

	return oapi.UpdateApplication200JSONResponse(applicationToAPI(app)), nil
}

func (a *api) DeleteApplication(ctx context.Context, req oapi.DeleteApplicationRequestObject) (oapi.DeleteApplicationResponseObject, error) {
	err := a.store.DeleteApplication(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.DeleteApplication404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The application does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delete application: %w", err)
	}

	return oapi.DeleteApplication204Response{}, nil
}

func applicationUpdateFromAPI(in oapi.ApplicationUpdate) (domain.ApplicationUpdate, error) {
	u := domain.ApplicationUpdate{
		CompanyID: in.CompanyId,
		Role:      in.Role,
		Status:    (*domain.Status)(in.Status),
		AppliedAt: in.AppliedAt,
		Notes:     in.Notes,
	}

	if in.ReferredBy.IsSpecified() {
		id := in.ReferredBy.GetOrEmpty()
		if id == 0 && !in.ReferredBy.IsNull() {
			return domain.ApplicationUpdate{}, domain.FieldErrors{"referred_by": "unknown person"}
		}
		u.ReferredBy = &id
	}

	return u, nil
}

func applicationToAPI(app domain.Application) oapi.Application {
	// Never nil
	postings := make([]oapi.Posting, 0, len(app.Postings))
	for _, p := range app.Postings {
		postings = append(postings, postingToAPI(p))
	}

	out := oapi.Application{
		Id:        app.ID,
		Company:   oapi.CompanyRef{Id: app.Company.ID, Name: app.Company.Name},
		Role:      app.Role,
		Status:    oapi.Status(app.Status),
		AppliedAt: app.AppliedAt,
		Notes:     nilIfEmpty(app.Notes),
		CreatedAt: app.CreatedAt,
		Postings:  postings,
	}
	if app.ReferredBy != nil {
		out.ReferredBy = &oapi.PersonRef{Id: app.ReferredBy.ID, Name: app.ReferredBy.Name}
	}

	return out
}
