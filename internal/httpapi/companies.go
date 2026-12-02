package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// CompanyStore is what the company endpoints need from storage.
type CompanyStore interface {
	CreateCompany(ctx context.Context, in domain.CompanyInput, now time.Time) (domain.Company, error)
	ListCompanies(ctx context.Context) ([]domain.Company, error)
	GetCompany(ctx context.Context, id int64) (domain.Company, error)
	UpdateCompany(ctx context.Context, id int64, u domain.CompanyUpdate, now time.Time) (domain.Company, error)
	DeleteCompany(ctx context.Context, id int64) error
}

func (a *api) ListCompanies(ctx context.Context, _ oapi.ListCompaniesRequestObject) (oapi.ListCompaniesResponseObject, error) {
	companies, err := a.store.ListCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}

	resp := make(oapi.ListCompanies200JSONResponse, 0, len(companies))
	for _, c := range companies {
		resp = append(resp, companyToAPI(c))
	}

	return resp, nil
}

func (a *api) CreateCompany(ctx context.Context, req oapi.CreateCompanyRequestObject) (oapi.CreateCompanyResponseObject, error) {
	in, err := domain.CompanyInput{Name: req.Body.Name}.Validate()
	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.CreateCompany422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}

	c, err := a.store.CreateCompany(ctx, in, a.now())
	if errors.Is(err, domain.ErrCompanyExists) {
		return oapi.CreateCompany409ApplicationProblemPlusJSONResponse{
			Code:  "company_exists",
			Title: "A company with this name already exists",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create company: %w", err)
	}

	return oapi.CreateCompany201JSONResponse(companyToAPI(c)), nil
}

func (a *api) GetCompany(ctx context.Context, req oapi.GetCompanyRequestObject) (oapi.GetCompanyResponseObject, error) {
	c, err := a.store.GetCompany(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.GetCompany404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The company does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get company: %w", err)
	}

	return oapi.GetCompany200JSONResponse(companyToAPI(c)), nil
}

func (a *api) UpdateCompany(ctx context.Context, req oapi.UpdateCompanyRequestObject) (oapi.UpdateCompanyResponseObject, error) {
	c, err := a.store.UpdateCompany(ctx, req.Id, domain.CompanyUpdate{Name: req.Body.Name}, a.now())
	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.UpdateCompany422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.UpdateCompany404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The company does not exist",
		}, nil
	}
	if errors.Is(err, domain.ErrCompanyExists) {
		return oapi.UpdateCompany409ApplicationProblemPlusJSONResponse{
			Code:  "company_exists",
			Title: "A company with this name already exists",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update company: %w", err)
	}

	return oapi.UpdateCompany200JSONResponse(companyToAPI(c)), nil
}

func (a *api) DeleteCompany(ctx context.Context, req oapi.DeleteCompanyRequestObject) (oapi.DeleteCompanyResponseObject, error) {
	err := a.store.DeleteCompany(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.DeleteCompany404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The company does not exist",
		}, nil
	}
	if errors.Is(err, domain.ErrCompanyInUse) {
		return oapi.DeleteCompany409ApplicationProblemPlusJSONResponse{
			Code:  "company_in_use",
			Title: "The company still has applications",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delete company: %w", err)
	}

	return oapi.DeleteCompany204Response{}, nil
}

func companyToAPI(c domain.Company) oapi.Company {
	return oapi.Company{
		Id:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
	}
}
