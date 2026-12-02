package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// Store is what the API needs from storage.
type Store interface {
	ApplicationStore
	CompanyStore
}

// ApplicationStore is what the application endpoints need from storage.
type ApplicationStore interface {
	CreateApplication(ctx context.Context, in domain.ApplicationInput, now time.Time) (int64, error)
	ListApplications(ctx context.Context) ([]domain.Application, error)
	ChangeApplicationStatus(ctx context.Context, id int64, status domain.Status, now time.Time) (domain.Application, error)
}

// api implements the operations in openapi.yaml.
type api struct {
	store Store
	now   func() time.Time
}

// NewAPI returns the API routes under /api/v1.
func NewAPI(store Store, now func() time.Time) http.Handler {
	strict := oapi.NewStrictHandler(&api{store: store, now: now}, nil)

	return oapi.HandlerWithOptions(strict, oapi.StdHTTPServerOptions{BaseURL: "/api/v1"})
}

func (a *api) ListApplications(ctx context.Context, _ oapi.ListApplicationsRequestObject) (oapi.ListApplicationsResponseObject, error) {
	apps, err := a.store.ListApplications(ctx)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}

	resp := make(oapi.ListApplications200JSONResponse, 0, len(apps))
	for _, app := range apps {
		resp = append(resp, toAPI(app))
	}

	return resp, nil
}

func (a *api) CreateApplication(ctx context.Context, req oapi.CreateApplicationRequestObject) (oapi.CreateApplicationResponseObject, error) {
	// The database stores whole seconds, so the response does too
	now := a.now().UTC().Truncate(time.Second)

	in, err := domain.ApplicationInput{
		Company:   req.Body.Company,
		Role:      req.Body.Role,
		Status:    domain.Status(req.Body.Status),
		AppliedAt: req.Body.AppliedAt,
	}.Validate(now)

	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.CreateApplication422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}

	id, err := a.store.CreateApplication(ctx, in, now)
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
	}

	return oapi.CreateApplication201JSONResponse(toAPI(domain.Application{
		ID:        id,
		Company:   in.Company,
		Role:      in.Role,
		Status:    in.Status,
		AppliedAt: in.AppliedAt,
		CreatedAt: now,
	})), nil
}

func (a *api) UpdateApplication(ctx context.Context, req oapi.UpdateApplicationRequestObject) (oapi.UpdateApplicationResponseObject, error) {
	status, err := domain.ParseStatus(string(req.Body.Status))
	if err != nil {
		return oapi.UpdateApplication422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string{"status": "must be a valid status"}),
		}, nil
	}

	// The database stores whole seconds, so the response does too
	now := a.now().UTC().Truncate(time.Second)

	app, err := a.store.ChangeApplicationStatus(ctx, req.Id, status, now)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.UpdateApplication404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The application does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("change application status: %w", err)
	}

	return oapi.UpdateApplication200JSONResponse(toAPI(app)), nil
}

func toAPI(app domain.Application) oapi.Application {
	return oapi.Application{
		Id:        app.ID,
		Company:   app.Company,
		Role:      app.Role,
		Status:    oapi.Status(app.Status),
		AppliedAt: app.AppliedAt,
		CreatedAt: app.CreatedAt,
	}
}
