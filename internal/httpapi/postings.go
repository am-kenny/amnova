package httpapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// PostingStore is what the posting endpoints need from storage.
type PostingStore interface {
	CreatePosting(ctx context.Context, in domain.PostingInput, now time.Time) (domain.Posting, error)
	DeletePosting(ctx context.Context, id int64) error
}

func (a *api) CreatePosting(ctx context.Context, req oapi.CreatePostingRequestObject) (oapi.CreatePostingResponseObject, error) {
	in, err := domain.PostingInput{
		ApplicationID: req.Body.ApplicationId,
		URL:           req.Body.Url,
	}.Validate()

	var p domain.Posting
	if err == nil {
		p, err = a.store.CreatePosting(ctx, in, a.now())
	}

	if fieldErrs, ok := errors.AsType[domain.FieldErrors](err); ok {
		return oapi.CreatePosting422ApplicationProblemPlusJSONResponse{
			Code:   "validation_failed",
			Title:  "The input is not valid",
			Errors: new(map[string]string(fieldErrs)),
		}, nil
	}
	if errors.Is(err, domain.ErrPostingExists) {
		return oapi.CreatePosting409ApplicationProblemPlusJSONResponse{
			Code:  "posting_exists",
			Title: "The application already has a posting with this URL",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create posting: %w", err)
	}

	return oapi.CreatePosting201JSONResponse(postingToAPI(p)), nil
}

func (a *api) DeletePosting(ctx context.Context, req oapi.DeletePostingRequestObject) (oapi.DeletePostingResponseObject, error) {
	err := a.store.DeletePosting(ctx, req.Id)
	if errors.Is(err, domain.ErrNotFound) {
		return oapi.DeletePosting404ApplicationProblemPlusJSONResponse{
			Code:  "not_found",
			Title: "The posting does not exist",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delete posting: %w", err)
	}

	return oapi.DeletePosting204Response{}, nil
}

func postingToAPI(p domain.Posting) oapi.Posting {
	return oapi.Posting{
		Id:            p.ID,
		ApplicationId: p.ApplicationID,
		Url:           p.URL,
		CreatedAt:     p.CreatedAt,
	}
}
