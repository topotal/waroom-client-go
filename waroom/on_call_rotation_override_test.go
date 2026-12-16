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
	testRotationUUID          = "660e8400-e29b-41d4-a716-446655440001"
	testRotationOverrideUUID  = "990e8400-e29b-41d4-a716-446655440001"
	testRotationOverridesPath = "/api/v0/on_call/rotations/" + testRotationUUID + "/overrides"
	testRotationOverridePath  = testRotationOverridesPath + "/" + testRotationOverrideUUID
)

var (
	testRotationID         = uuid.MustParse(testRotationUUID)
	testRotationOverrideID = uuid.MustParse(testRotationOverrideUUID)
)

func newOnCallRotationOverrideTestClient(t *testing.T, mux *http.ServeMux) (*Client, func()) {
	t.Helper()
	return testutil.SetupTestClient(t, mux, func(baseURL string) (*Client, error) {
		return NewClient(context.Background(), WithAPIKey("test-api-key"), WithBaseURL(baseURL))
	})
}

type onCallRotationOverrideErrorTest struct {
	name       string
	handler    http.HandlerFunc
	wantAPIErr *APIError
}

func onCallRotationOverrideCommonErrorTests(t *testing.T) []onCallRotationOverrideErrorTest {
	return []onCallRotationOverrideErrorTest{
		{
			name:       "unauthorized error",
			handler:    testutil.UnauthorizedHandler(t),
			wantAPIErr: &APIError{StatusCode: http.StatusUnauthorized, Messages: []string{"Not Authenticated"}},
		},
		{
			name:       "payment required error",
			handler:    testutil.PaymentRequiredHandler(t),
			wantAPIErr: &APIError{StatusCode: http.StatusPaymentRequired, Messages: []string{"Payment Required"}},
		},
		{
			name:       "not found error",
			handler:    testutil.NotFoundHandler(t),
			wantAPIErr: &APIError{StatusCode: http.StatusNotFound, Messages: []string{"Not found"}},
		},
		{
			name:       "server error",
			handler:    testutil.InternalServerErrorHandler(),
			wantAPIErr: nil,
		},
	}
}

func onCallRotationOverrideWriteErrorTests(t *testing.T) []onCallRotationOverrideErrorTest {
	return append(onCallRotationOverrideCommonErrorTests(t),
		onCallRotationOverrideErrorTest{
			name:       "bad request error",
			handler:    testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_bad_request_error.json", testutil.WithStatus(http.StatusBadRequest)),
			wantAPIErr: &APIError{StatusCode: http.StatusBadRequest, Messages: []string{"param is missing or the value is empty: override"}},
		},
		onCallRotationOverrideErrorTest{
			name:       "unprocessable entity error",
			handler:    testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_unprocessable_entity_error.json", testutil.WithStatus(http.StatusUnprocessableEntity)),
			wantAPIErr: &APIError{StatusCode: http.StatusUnprocessableEntity, Messages: []string{"End at must be after start at"}},
		},
	)
}

func TestOnCallRotationOverrideService_List(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testRotationOverridesPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		q := r.URL.Query()
		assert.Equal(t, "true", q.Get("include_expired"))
		assert.Equal(t, "2", q.Get("page"))
		assert.Equal(t, "50", q.Get("per_page"))
		testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_list_response.json")(w, r)
	})

	client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
	defer cleanup()

	params := ListOnCallRotationOverridesParams{
		RotationUUID: testRotationID,
		Page:         NewOptInt(2),
		PerPage:      NewOptInt(50),
	}
	params.IncludeExpired.SetTo(true)

	overrides, err := client.OnCallRotationOverrides.List(context.Background(), params)
	require.NoError(t, err)
	require.Len(t, overrides, 2)

	first := overrides[0]
	assert.Equal(t, testRotationOverrideID, first.UUID)
	assert.Equal(t, "auth0|bob", first.User.Sub)
	replaced, ok := first.ReplacedUser.Get()
	require.True(t, ok)
	assert.Equal(t, "auth0|alice", replaced.Sub)
	assert.Equal(t, time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC), first.StartAt.UTC())
	assert.Equal(t, time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC), first.EndAt.UTC())
	reason, ok := first.Reason.Get()
	require.True(t, ok)
	assert.Equal(t, "Covering for a trip", reason)

	second := overrides[1]
	assert.True(t, second.ReplacedUser.IsNull())
	assert.True(t, second.Reason.IsNull())
}

func TestOnCallRotationOverrideService_List_Errors(t *testing.T) {
	for _, tt := range onCallRotationOverrideCommonErrorTests(t) {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testRotationOverridesPath, tt.handler)

			client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
			defer cleanup()

			overrides, err := client.OnCallRotationOverrides.List(context.Background(), ListOnCallRotationOverridesParams{RotationUUID: testRotationID})
			require.Error(t, err)
			assert.Nil(t, overrides)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: list on-call rotation overrides:")
		})
	}
}

func TestOnCallRotationOverrideService_Get(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testRotationOverridePath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_get_response.json")(w, r)
	})

	client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
	defer cleanup()

	override, err := client.OnCallRotationOverrides.Get(context.Background(), GetOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
	require.NoError(t, err)
	assert.Equal(t, testRotationOverrideID, override.UUID)
	assert.Equal(t, "auth0|bob", override.User.Sub)
}

func TestOnCallRotationOverrideService_Get_Errors(t *testing.T) {
	for _, tt := range onCallRotationOverrideCommonErrorTests(t) {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testRotationOverridePath, tt.handler)

			client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
			defer cleanup()

			override, err := client.OnCallRotationOverrides.Get(context.Background(), GetOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
			require.Error(t, err)
			assert.Nil(t, override)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: get on-call rotation override:")
		})
	}
}

func TestOnCallRotationOverrideService_Create(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testRotationOverridesPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)

		var body map[string]map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{
			"user_sub": "auth0|bob",
			"start_at": "2026-12-08T09:00:00Z",
			"end_at":   "2026-12-09T09:00:00Z",
			"reason":   "Covering for a trip",
		}, body["override"])

		testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_create_response.json", testutil.WithStatus(http.StatusCreated))(w, r)
	})

	client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
	defer cleanup()

	req := CreateOnCallRotationOverrideReq{
		UserSub: "auth0|bob",
		StartAt: "2026-12-08T09:00:00Z",
		EndAt:   "2026-12-09T09:00:00Z",
		Reason:  NewOptNilString("Covering for a trip"),
	}
	override, err := client.OnCallRotationOverrides.Create(context.Background(), req, CreateOnCallRotationOverrideParams{RotationUUID: testRotationID})
	require.NoError(t, err)
	assert.Equal(t, testRotationOverrideID, override.UUID)
	assert.Equal(t, "auth0|bob", override.User.Sub)
}

func TestOnCallRotationOverrideService_Create_Errors(t *testing.T) {
	for _, tt := range onCallRotationOverrideWriteErrorTests(t) {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testRotationOverridesPath, tt.handler)

			client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
			defer cleanup()

			req := CreateOnCallRotationOverrideReq{UserSub: "auth0|bob", StartAt: "2026-12-08T09:00:00Z", EndAt: "2026-12-09T09:00:00Z"}
			override, err := client.OnCallRotationOverrides.Create(context.Background(), req, CreateOnCallRotationOverrideParams{RotationUUID: testRotationID})
			require.Error(t, err)
			assert.Nil(t, override)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: create on-call rotation override:")
		})
	}
}

func TestOnCallRotationOverrideService_Update(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testRotationOverridePath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)

		var body map[string]map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		// Only the fields that were set are sent; a null reason clears it.
		assert.Equal(t, map[string]any{
			"end_at": "2026-12-10T09:00:00Z",
			"reason": nil,
		}, body["override"])

		testutil.JSONFixtureHandler(t, "testdata/on_call_rotation_override_update_response.json")(w, r)
	})

	client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
	defer cleanup()

	req := UpdateOnCallRotationOverrideReq{EndAt: NewOptString("2026-12-10T09:00:00Z")}
	req.Reason.SetToNull()
	override, err := client.OnCallRotationOverrides.Update(context.Background(), req, UpdateOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
	require.NoError(t, err)
	assert.Equal(t, testRotationOverrideID, override.UUID)
}

func TestOnCallRotationOverrideService_Update_Errors(t *testing.T) {
	for _, tt := range onCallRotationOverrideWriteErrorTests(t) {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testRotationOverridePath, tt.handler)

			client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
			defer cleanup()

			req := UpdateOnCallRotationOverrideReq{EndAt: NewOptString("2026-12-10T09:00:00Z")}
			override, err := client.OnCallRotationOverrides.Update(context.Background(), req, UpdateOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
			require.Error(t, err)
			assert.Nil(t, override)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: update on-call rotation override:")
		})
	}
}

func TestOnCallRotationOverrideService_Delete(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(testRotationOverridePath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	})

	client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
	defer cleanup()

	err := client.OnCallRotationOverrides.Delete(context.Background(), DeleteOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
	require.NoError(t, err)
}

func TestOnCallRotationOverrideService_Delete_Errors(t *testing.T) {
	for _, tt := range onCallRotationOverrideCommonErrorTests(t) {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(testRotationOverridePath, tt.handler)

			client, cleanup := newOnCallRotationOverrideTestClient(t, mux)
			defer cleanup()

			err := client.OnCallRotationOverrides.Delete(context.Background(), DeleteOnCallRotationOverrideParams{RotationUUID: testRotationID, UUID: testRotationOverrideID})
			require.Error(t, err)
			assertAPIError(t, err, tt.wantAPIErr, "waroom: delete on-call rotation override:")
		})
	}
}
