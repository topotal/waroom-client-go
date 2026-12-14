package waroom

import (
	"context"
	"fmt"
	"net/http"

	gen "github.com/topotal/waroom-client-go/internal/ogen"
)

// OnCallRotationService handles communication with the on-call rotation
// related methods of the Waroom API. Use it via Client.OnCallRotations.
//
// A rotation belongs to an on-call team (Client.OnCallTeams). To change the
// order of a team's rotations, use OnCallTeamService.UpdateRotationOrder.
type OnCallRotationService service

// Get returns the rotation identified by params.UUID, with the UUID of the
// team it belongs to and its current on-duty participant.
func (s *OnCallRotationService) Get(ctx context.Context, params GetOnCallRotationParams) (*OnCallRotation, error) {
	res, err := s.client.raw.GetOnCallRotation(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: get on-call rotation: %w", err)
	}

	switch res := res.(type) {
	case *gen.GetOnCallRotationOK:
		return &res.Rotation, nil
	case *gen.GetOnCallRotationUnauthorized:
		return nil, fmt.Errorf("waroom: get on-call rotation: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.GetOnCallRotationPaymentRequired:
		return nil, fmt.Errorf("waroom: get on-call rotation: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.GetOnCallRotationNotFound:
		return nil, fmt.Errorf("waroom: get on-call rotation: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	default:
		return nil, fmt.Errorf("waroom: get on-call rotation: unhandled response %T", res)
	}
}

// Create adds a rotation to the on-call team identified by params.UUID (the
// team UUID). The rotation is placed last in the team's order.
func (s *OnCallRotationService) Create(ctx context.Context, req CreateOnCallRotationReq, params CreateOnCallRotationParams) (*CreatedOnCallRotation, error) {
	res, err := s.client.raw.CreateOnCallRotation(ctx, &gen.CreateOnCallRotationReq{Rotation: req}, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", err)
	}

	switch res := res.(type) {
	case *gen.CreateOnCallRotationCreated:
		return &res.Rotation, nil
	case *gen.CreateOnCallRotationBadRequest:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusBadRequest, Messages: optMessages(res.Error)})
	case *gen.CreateOnCallRotationUnauthorized:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.CreateOnCallRotationForbidden:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusForbidden, Messages: []string{res.Error}})
	case *gen.CreateOnCallRotationPaymentRequired:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.CreateOnCallRotationNotFound:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	case *gen.CreateOnCallRotationUnprocessableEntity:
		return nil, fmt.Errorf("waroom: create on-call rotation: %w", &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: res.Errors})
	default:
		return nil, fmt.Errorf("waroom: create on-call rotation: unhandled response %T", res)
	}
}

// Update updates only the fields set in req. req.Participants and
// req.TimeSlots replace the current ones only when non-nil: a nil slice keeps
// them, an empty slice clears them. The rotation's position in the team does
// not change.
func (s *OnCallRotationService) Update(ctx context.Context, req UpdateOnCallRotationReq, params UpdateOnCallRotationParams) (*UpdatedOnCallRotation, error) {
	res, err := s.client.raw.UpdateOnCallRotation(ctx, &gen.UpdateOnCallRotationReq{Rotation: req}, params)
	if err != nil {
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", err)
	}

	switch res := res.(type) {
	case *gen.UpdateOnCallRotationOK:
		return &res.Rotation, nil
	case *gen.UpdateOnCallRotationBadRequest:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusBadRequest, Messages: optMessages(res.Error)})
	case *gen.UpdateOnCallRotationUnauthorized:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.UpdateOnCallRotationForbidden:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusForbidden, Messages: []string{res.Error}})
	case *gen.UpdateOnCallRotationPaymentRequired:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.UpdateOnCallRotationNotFound:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	case *gen.UpdateOnCallRotationUnprocessableEntity:
		return nil, fmt.Errorf("waroom: update on-call rotation: %w", &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: res.Errors})
	default:
		return nil, fmt.Errorf("waroom: update on-call rotation: unhandled response %T", res)
	}
}

// Delete deletes the rotation with its participants, time slots and
// overrides. The rotations after it move up by one. The last rotation of a
// team can also be deleted, leaving the team with no rotations.
func (s *OnCallRotationService) Delete(ctx context.Context, params DeleteOnCallRotationParams) error {
	res, err := s.client.raw.DeleteOnCallRotation(ctx, params)
	if err != nil {
		return fmt.Errorf("waroom: delete on-call rotation: %w", err)
	}

	switch res := res.(type) {
	case *gen.DeleteOnCallRotationNoContent:
		return nil
	case *gen.DeleteOnCallRotationUnauthorized:
		return fmt.Errorf("waroom: delete on-call rotation: %w", &APIError{StatusCode: http.StatusUnauthorized, Messages: res.Errors})
	case *gen.DeleteOnCallRotationForbidden:
		return fmt.Errorf("waroom: delete on-call rotation: %w", &APIError{StatusCode: http.StatusForbidden, Messages: []string{res.Error}})
	case *gen.DeleteOnCallRotationPaymentRequired:
		return fmt.Errorf("waroom: delete on-call rotation: %w", &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{res.Error}})
	case *gen.DeleteOnCallRotationNotFound:
		return fmt.Errorf("waroom: delete on-call rotation: %w", &APIError{StatusCode: http.StatusNotFound, Messages: optMessages(res.Error)})
	default:
		return fmt.Errorf("waroom: delete on-call rotation: unhandled response %T", res)
	}
}
