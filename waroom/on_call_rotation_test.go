package waroom

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroom-client-go/internal/testutil"
)

const (
	testOnCallRotationUUID      = "660e8400-e29b-41d4-a716-446655440001"
	testOnCallRotationPath      = "/api/v0/on_call/rotations/" + testOnCallRotationUUID
	testOnCallTeamRotationsPath = testOnCallTeamPath + "/rotations"
)

var testOnCallRotationID = uuid.MustParse(testOnCallRotationUUID)

var (
	onCallRotationUnauthorizedErr        = &APIError{StatusCode: http.StatusUnauthorized, Messages: []string{"Not Authenticated"}}
	onCallRotationForbiddenErr           = &APIError{StatusCode: http.StatusForbidden, Messages: []string{"Forbidden. The API key is read only and cannot be used for requests other than GET."}}
	onCallRotationPaymentRequiredErr     = &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{"Payment Required"}}
	onCallRotationNotFoundErr            = &APIError{StatusCode: http.StatusNotFound, Messages: []string{"Not found"}}
	onCallRotationBadRequestErr          = &APIError{StatusCode: http.StatusBadRequest, Messages: []string{"param is missing or the value is empty: rotation"}}
	onCallRotationUnprocessableEntityErr = &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: []string{"Participants user must have a verified phone number"}}
)

type onCallRotationErrorCase struct {
	name       string
	handler    func(t *testing.T) http.HandlerFunc
	wantAPIErr *APIError
}

func newOnCallRotationTestClient(t *testing.T, mux *http.ServeMux) (*Client, func()) {
	t.Helper()
	return testutil.SetupTestClient(t, mux, func(baseURL string) (*Client, error) {
		return NewClient(context.Background(), WithAPIKey("test-api-key"), WithBaseURL(baseURL))
	})
}

func onCallRotationBadRequestHandler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_bad_request_error.json", testutil.WithStatus(http.StatusBadRequest))
}

func onCallRotationUnprocessableEntityHandler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_unprocessable_entity_error.json", testutil.WithStatus(http.StatusUnprocessableEntity))
}

func onCallRotationServerErrorHandler(*testing.T) http.HandlerFunc {
	return testutil.InternalServerErrorHandler()
}

func onCallRotationWriteErrorCases() []onCallRotationErrorCase {
	return []onCallRotationErrorCase{
		{name: "bad request error", handler: onCallRotationBadRequestHandler, wantAPIErr: onCallRotationBadRequestErr},
		{name: "unauthorized error", handler: testutil.UnauthorizedHandler, wantAPIErr: onCallRotationUnauthorizedErr},
		{name: "forbidden error", handler: testutil.ForbiddenHandler, wantAPIErr: onCallRotationForbiddenErr},
		{name: "payment required error", handler: testutil.PaymentRequiredHandler, wantAPIErr: onCallRotationPaymentRequiredErr},
		{name: "not found error", handler: testutil.NotFoundHandler, wantAPIErr: onCallRotationNotFoundErr},
		{name: "unprocessable entity error", handler: onCallRotationUnprocessableEntityHandler, wantAPIErr: onCallRotationUnprocessableEntityErr},
		{name: "server error", handler: onCallRotationServerErrorHandler, wantAPIErr: nil},
	}
}

func TestOnCallRotationService_Get(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallRotationPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_get_response.json")(w, r)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	rotation, err := client.OnCallRotations.Get(context.Background(), GetOnCallRotationParams{UUID: testOnCallRotationID})

	require.NoError(t, err)
	require.NotNil(t, rotation)
	assert.Equal(t, testOnCallRotationID, rotation.UUID)
	assert.Equal(t, testOnCallTeamID, rotation.TeamUUID)
	assert.Equal(t, 0, rotation.Position)
	assert.Equal(t, "Asia/Tokyo", rotation.Timezone)
	assert.True(t, rotation.StartedAt.Equal(time.Date(2026, 11, 2, 1, 0, 0, 0, time.UTC)))
	assert.Equal(t, 7, rotation.IntervalDays)
	wday, ok := rotation.ShiftHandoffWday.Get()
	require.True(t, ok)
	assert.Equal(t, 1, wday)
	assert.Equal(t, "10:00", rotation.ShiftHandoffTime)
	require.Len(t, rotation.TimeSlots, 1)
	assert.Equal(t, "18:00", rotation.TimeSlots[0].EndTime)
	require.Len(t, rotation.Participants, 2)
	assert.Equal(t, "auth0|alice", rotation.Participants[0].User.Sub)
	assert.True(t, rotation.Participants[1].Absent)
	onDuty, ok := rotation.OnDutyParticipant.Get()
	require.True(t, ok)
	assert.Equal(t, "auth0|alice", onDuty.User.Sub)
}

func TestOnCallRotationService_Get_Errors(t *testing.T) {
	tests := []onCallRotationErrorCase{
		{name: "unauthorized error", handler: testutil.UnauthorizedHandler, wantAPIErr: onCallRotationUnauthorizedErr},
		{name: "payment required error", handler: testutil.PaymentRequiredHandler, wantAPIErr: onCallRotationPaymentRequiredErr},
		{name: "not found error", handler: testutil.NotFoundHandler, wantAPIErr: onCallRotationNotFoundErr},
		{name: "server error", handler: onCallRotationServerErrorHandler, wantAPIErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testOnCallRotationPath, tt.handler(t))

			client, cleanup := newOnCallRotationTestClient(t, mux)
			defer cleanup()

			rotation, err := client.OnCallRotations.Get(context.Background(), GetOnCallRotationParams{UUID: testOnCallRotationID})

			require.Error(t, err)
			assert.Nil(t, rotation)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: get on-call rotation:")
		})
	}
}

func TestOnCallRotationService_Create(t *testing.T) {
	fixture := testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_create_response.json", testutil.WithStatus(http.StatusCreated))

	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallTeamRotationsPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{
			"rotation": map[string]any{
				"timezone":           "Asia/Tokyo",
				"started_at":         "2026-11-02T09:00:00+09:00",
				"shift_handoff_time": "09:00",
				"shift_handoff_wday": nil,
				"interval_days":      float64(1),
				"participants": []any{
					map[string]any{"user_sub": "auth0|alice", "position": float64(0)},
				},
				"time_slots": []any{
					map[string]any{"day_of_week": float64(6), "start_time": "00:00", "end_time": "23:59"},
				},
			},
		}, body)

		fixture(w, r)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	req := CreateOnCallRotationReq{
		Timezone:         "Asia/Tokyo",
		StartedAt:        "2026-11-02T09:00:00+09:00",
		ShiftHandoffTime: "09:00",
		IntervalDays:     NewOptInt(1),
		Participants: []CreateOnCallRotationParticipantReq{
			{UserSub: "auth0|alice", Position: 0},
		},
		TimeSlots: []CreateOnCallRotationTimeSlotReq{
			{DayOfWeek: 6, StartTime: "00:00", EndTime: "23:59"},
		},
	}
	req.ShiftHandoffWday.SetToNull()

	rotation, err := client.OnCallRotations.Create(context.Background(), req, CreateOnCallRotationParams{UUID: testOnCallTeamID})

	require.NoError(t, err)
	require.NotNil(t, rotation)
	assert.Equal(t, uuid.MustParse("660e8400-e29b-41d4-a716-446655440002"), rotation.UUID)
	assert.Equal(t, testOnCallTeamID, rotation.TeamUUID)
	assert.Equal(t, 1, rotation.Position)
	assert.Equal(t, 1, rotation.IntervalDays)
	assert.True(t, rotation.ShiftHandoffWday.IsNull())
	require.Len(t, rotation.Participants, 1)
}

// Only the required fields are sent when the optional ones are left unset.
func TestOnCallRotationService_Create_RequiredFieldsOnly(t *testing.T) {
	fixture := testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_create_response.json", testutil.WithStatus(http.StatusCreated))

	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallTeamRotationsPath, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{
			"rotation": map[string]any{
				"timezone":           "Asia/Tokyo",
				"started_at":         "2026-11-02T09:00:00+09:00",
				"shift_handoff_time": "09:00",
			},
		}, body)

		fixture(w, r)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	rotation, err := client.OnCallRotations.Create(context.Background(), CreateOnCallRotationReq{
		Timezone:         "Asia/Tokyo",
		StartedAt:        "2026-11-02T09:00:00+09:00",
		ShiftHandoffTime: "09:00",
	}, CreateOnCallRotationParams{UUID: testOnCallTeamID})

	require.NoError(t, err)
	require.NotNil(t, rotation)
}

func TestOnCallRotationService_Create_Errors(t *testing.T) {
	for _, tt := range onCallRotationWriteErrorCases() {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testOnCallTeamRotationsPath, tt.handler(t))

			client, cleanup := newOnCallRotationTestClient(t, mux)
			defer cleanup()

			rotation, err := client.OnCallRotations.Create(context.Background(), CreateOnCallRotationReq{
				Timezone:         "Asia/Tokyo",
				StartedAt:        "2026-11-02T09:00:00+09:00",
				ShiftHandoffTime: "09:00",
			}, CreateOnCallRotationParams{UUID: testOnCallTeamID})

			require.Error(t, err)
			assert.Nil(t, rotation)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: create on-call rotation:")
		})
	}
}

func TestOnCallRotationService_Update(t *testing.T) {
	fixture := testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_update_response.json")

	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallRotationPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		// participants and time_slots are empty, so they are sent as [] to
		// clear them; nil slices would be omitted.
		assert.Equal(t, map[string]any{
			"rotation": map[string]any{
				"shift_handoff_time": "18:00",
				"shift_handoff_wday": float64(3),
				"interval_days":      float64(14),
				"participants":       []any{},
				"time_slots":         []any{},
			},
		}, body)

		fixture(w, r)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	rotation, err := client.OnCallRotations.Update(context.Background(), UpdateOnCallRotationReq{
		ShiftHandoffTime: NewOptString("18:00"),
		ShiftHandoffWday: NewOptNillInt(3),
		IntervalDays:     NewOptInt(14),
		Participants:     []UpdateOnCallRotationParticipantReq{},
		TimeSlots:        []UpdateOnCallRotationTimeSlotReq{},
	}, UpdateOnCallRotationParams{UUID: testOnCallRotationID})

	require.NoError(t, err)
	require.NotNil(t, rotation)
	assert.Equal(t, testOnCallRotationID, rotation.UUID)
	assert.Equal(t, testOnCallTeamID, rotation.TeamUUID)
	assert.Equal(t, 14, rotation.IntervalDays)
	assert.Equal(t, "18:00", rotation.ShiftHandoffTime)
	assert.Empty(t, rotation.Participants)
	assert.Empty(t, rotation.TimeSlots)
	assert.True(t, rotation.OnDutyParticipant.IsNull())
}

// Fields left unset, including nil participants and time_slots, are omitted
// so that the current values are kept.
func TestOnCallRotationService_Update_OmitsUnsetFields(t *testing.T) {
	fixture := testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_update_response.json")

	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallRotationPath, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{
			"rotation": map[string]any{
				"timezone": "UTC",
			},
		}, body)

		fixture(w, r)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	rotation, err := client.OnCallRotations.Update(context.Background(), UpdateOnCallRotationReq{
		Timezone: NewOptString("UTC"),
	}, UpdateOnCallRotationParams{UUID: testOnCallRotationID})

	require.NoError(t, err)
	require.NotNil(t, rotation)
}

func TestOnCallRotationService_Update_Errors(t *testing.T) {
	for _, tt := range onCallRotationWriteErrorCases() {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testOnCallRotationPath, tt.handler(t))

			client, cleanup := newOnCallRotationTestClient(t, mux)
			defer cleanup()

			rotation, err := client.OnCallRotations.Update(context.Background(), UpdateOnCallRotationReq{
				Timezone: NewOptString("UTC"),
			}, UpdateOnCallRotationParams{UUID: testOnCallRotationID})

			require.Error(t, err)
			assert.Nil(t, rotation)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: update on-call rotation:")
		})
	}
}

func TestOnCallRotationService_Delete(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testOnCallRotationPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	})

	client, cleanup := newOnCallRotationTestClient(t, mux)
	defer cleanup()

	err := client.OnCallRotations.Delete(context.Background(), DeleteOnCallRotationParams{UUID: testOnCallRotationID})

	require.NoError(t, err)
}

func TestOnCallRotationService_Delete_Errors(t *testing.T) {
	tests := []onCallRotationErrorCase{
		{name: "unauthorized error", handler: testutil.UnauthorizedHandler, wantAPIErr: onCallRotationUnauthorizedErr},
		{name: "forbidden error", handler: testutil.ForbiddenHandler, wantAPIErr: onCallRotationForbiddenErr},
		{name: "payment required error", handler: testutil.PaymentRequiredHandler, wantAPIErr: onCallRotationPaymentRequiredErr},
		{name: "not found error", handler: testutil.NotFoundHandler, wantAPIErr: onCallRotationNotFoundErr},
		{name: "server error", handler: onCallRotationServerErrorHandler, wantAPIErr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testOnCallRotationPath, tt.handler(t))

			client, cleanup := newOnCallRotationTestClient(t, mux)
			defer cleanup()

			err := client.OnCallRotations.Delete(context.Background(), DeleteOnCallRotationParams{UUID: testOnCallRotationID})

			require.Error(t, err)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: delete on-call rotation:")
		})
	}
}
