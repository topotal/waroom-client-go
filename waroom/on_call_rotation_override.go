package waroom

import (
	"context"
	"fmt"
	"net/http"

	gen "github.com/topotal/waroom-client-go/internal/ogen"
)

// OnCallRotationOverrideService handles communication with the on-call
// rotation override related methods of the Waroom API. Use it via
// Client.OnCallRotationOverrides.
//
// An override makes another user the on-duty person of a rotation for a
// period. The rotation UUID is rotations[].UUID of an on-call team
// (Client.OnCallTeams).
type OnCallRotationOverrideService service

// List returns the overrides of the rotation identified by
// params.RotationUUID, ordered by start time. By default only overrides that
// have not ended are returned; set params.IncludeExpired to also return
// finished ones.
func (s *OnCallRotationOverrideService) List(ctx context.Context, params ListOnCallRotationOverridesParams) ([]OnCallRotationOverrideListItem, error) {
	res, err := s.client.raw.ListOnCallRotationOverrides(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: list on-call rotation overrides: %w", err)
	}

	switch res := res.(type) {
	case *gen.ListOnCallRotationOverridesOK:
		return res.Overrides, nil
	case *gen.ListOnCallRotationOverridesUnauthorized:
		return nil, fmt.Errorf("waroom: list on-call rotation overrides: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.ListOnCallRotationOverridesPaymentRequired:
		return nil, fmt.Errorf("waroom: list on-call rotation overrides: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.ListOnCallRotationOverridesNotFound:
		return nil, fmt.Errorf("waroom: list on-call rotation overrides: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	default:
		return nil, fmt.Errorf("waroom: list on-call rotation overrides: unhandled response %T", res)
	}
}

// Get returns an override of a rotation.
func (s *OnCallRotationOverrideService) Get(ctx context.Context, params GetOnCallRotationOverrideParams) (*OnCallRotationOverride, error) {
	res, err := s.client.raw.GetOnCallRotationOverride(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: get on-call rotation override: %w", err)
	}

	switch res := res.(type) {
	case *gen.GetOnCallRotationOverrideOK:
		return &res.Override, nil
	case *gen.GetOnCallRotationOverrideUnauthorized:
		return nil, fmt.Errorf("waroom: get on-call rotation override: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.GetOnCallRotationOverridePaymentRequired:
		return nil, fmt.Errorf("waroom: get on-call rotation override: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.GetOnCallRotationOverrideNotFound:
		return nil, fmt.Errorf("waroom: get on-call rotation override: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	default:
		return nil, fmt.Errorf("waroom: get on-call rotation override: unhandled response %T", res)
	}
}

// Create registers an override of a rotation. From req.StartAt until just
// before req.EndAt, req.UserSub is on duty instead of the scheduled person.
// The user must have a verified phone number; a user who is not a member of
// the rotation counts toward the plan's responder limit (402 when exceeded).
func (s *OnCallRotationOverrideService) Create(ctx context.Context, req CreateOnCallRotationOverrideReq, params CreateOnCallRotationOverrideParams) (*CreatedOnCallRotationOverride, error) {
	res, err := s.client.raw.CreateOnCallRotationOverride(ctx, &gen.CreateOnCallRotationOverrideReq{Override: req}, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", err)
	}

	switch res := res.(type) {
	case *gen.CreateOnCallRotationOverrideCreated:
		return &res.Override, nil
	case *gen.CreateOnCallRotationOverrideBadRequest:
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", &APIError{StatusCode: http.StatusBadRequest, Messages: optMessages(res.Error)})
	case *gen.CreateOnCallRotationOverrideUnauthorized:
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.CreateOnCallRotationOverridePaymentRequired:
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.CreateOnCallRotationOverrideNotFound:
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	case *gen.CreateOnCallRotationOverrideUnprocessableEntity:
		return nil, fmt.Errorf("waroom: create on-call rotation override: %w", &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: res.Errors})
	default:
		return nil, fmt.Errorf("waroom: create on-call rotation override: unhandled response %T", res)
	}
}

// Update updates an override of a rotation. Only the fields set in req are
// changed; setting req.Reason to null clears the reason.
func (s *OnCallRotationOverrideService) Update(ctx context.Context, req UpdateOnCallRotationOverrideReq, params UpdateOnCallRotationOverrideParams) (*UpdatedOnCallRotationOverride, error) {
	res, err := s.client.raw.UpdateOnCallRotationOverride(ctx, &gen.UpdateOnCallRotationOverrideReq{Override: req}, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", err)
	}

	switch res := res.(type) {
	case *gen.UpdateOnCallRotationOverrideOK:
		return &res.Override, nil
	case *gen.UpdateOnCallRotationOverrideBadRequest:
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", &APIError{StatusCode: http.StatusBadRequest, Messages: optMessages(res.Error)})
	case *gen.UpdateOnCallRotationOverrideUnauthorized:
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.UpdateOnCallRotationOverridePaymentRequired:
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.UpdateOnCallRotationOverrideNotFound:
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	case *gen.UpdateOnCallRotationOverrideUnprocessableEntity:
		return nil, fmt.Errorf("waroom: update on-call rotation override: %w", &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: res.Errors})
	default:
		return nil, fmt.Errorf("waroom: update on-call rotation override: unhandled response %T", res)
	}
}

// Delete deletes an override of a rotation.
func (s *OnCallRotationOverrideService) Delete(ctx context.Context, params DeleteOnCallRotationOverrideParams) error {
	res, err := s.client.raw.DeleteOnCallRotationOverride(ctx, params)
	if err != nil {
		return fmt.Errorf("waroom: delete on-call rotation override: %w", err)
	}

	switch res := res.(type) {
	case *gen.DeleteOnCallRotationOverrideNoContent:
		return nil
	case *gen.DeleteOnCallRotationOverrideUnauthorized:
		return fmt.Errorf("waroom: delete on-call rotation override: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.DeleteOnCallRotationOverridePaymentRequired:
		return fmt.Errorf("waroom: delete on-call rotation override: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.DeleteOnCallRotationOverrideNotFound:
		return fmt.Errorf("waroom: delete on-call rotation override: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	default:
		return fmt.Errorf("waroom: delete on-call rotation override: unhandled response %T", res)
	}
}
