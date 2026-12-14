package waroom

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	gen "github.com/topotal/waroom-client-go/internal/ogen"
	"github.com/topotal/waroom-client-go/internal/testutil"
)

// A read only API key gets 403 on every request other than GET.
func TestWriteMethods_Forbidden(t *testing.T) {
	ctx := context.Background()
	wantAPIErr := &APIError{
		StatusCode: http.StatusForbidden,
		Messages:   []string{"Forbidden. The API key is read only and cannot be used for requests other than GET."},
	}

	tests := []struct {
		name       string
		wantPrefix string
		call       func(c *Client) error
	}{
		{"ActionItems.Create", "waroom: create incident action item:", func(c *Client) error {
			_, err := c.ActionItems.Create(ctx, CreateActionItemReq{Title: "title"}, CreateIncidentActionItemParams{})
			return err
		}},
		{"ActionItems.Update", "waroom: update incident action item:", func(c *Client) error {
			_, err := c.ActionItems.Update(ctx, UpdateActionItemReq{}, UpdateIncidentActionItemParams{})
			return err
		}},
		{"ActionItems.Delete", "waroom: delete incident action item:", func(c *Client) error {
			return c.ActionItems.Delete(ctx, DeleteIncidentActionItemParams{})
		}},
		{"Incidents.Create", "waroom: create incident:", func(c *Client) error {
			_, err := c.Incidents.Create(ctx, CreateIncidentReq{Severity: gen.CreateIncidentReqIncidentSeverityLow})
			return err
		}},
		{"Incidents.Update", "waroom: update incident:", func(c *Client) error {
			_, err := c.Incidents.Update(ctx, UpdateIncidentReq{}, UpdateIncidentParams{})
			return err
		}},
		{"Incidents.Delete", "waroom: delete incident:", func(c *Client) error {
			return c.Incidents.Delete(ctx, DeleteIncidentParams{})
		}},
		{"Incidents.UpdateStatus", "waroom: update incident status:", func(c *Client) error {
			_, err := c.Incidents.UpdateStatus(ctx, UpdateIncidentStatusReq("investigating"), UpdateIncidentStatusParams{})
			return err
		}},
		{"Incidents.UpdateSeverity", "waroom: update incident severity:", func(c *Client) error {
			_, err := c.Incidents.UpdateSeverity(ctx, UpdateIncidentSeverityReq("high"), UpdateIncidentSeverityParams{})
			return err
		}},
		{"Incidents.UpdateCommander", "waroom: update incident commander:", func(c *Client) error {
			_, err := c.Incidents.UpdateCommander(ctx, UpdateIncidentCommanderReq{}, UpdateIncidentCommanderParams{})
			return err
		}},
		{"Incidents.UpdateResponders", "waroom: update incident responders:", func(c *Client) error {
			_, err := c.Incidents.UpdateResponders(ctx, UpdateIncidentRespondersReq{ResponderNicknames: []string{}}, UpdateIncidentRespondersParams{})
			return err
		}},
		{"Incidents.CreateMetrics", "waroom: create incident metrics:", func(c *Client) error {
			_, err := c.Incidents.CreateMetrics(ctx, CreateIncidentMetricsReq{ActivityAction: gen.CreateIncidentMetricsReqActivityActionDetected}, CreateIncidentMetricsParams{})
			return err
		}},
		{"IncidentDescriptionTemplate.Update", "waroom: update incident description template:", func(c *Client) error {
			_, err := c.IncidentDescriptionTemplate.Update(ctx, UpdateIncidentDescriptionTemplateReq{})
			return err
		}},
		{"IncidentDescriptionTemplate.Delete", "waroom: delete incident description template:", func(c *Client) error {
			return c.IncidentDescriptionTemplate.Delete(ctx)
		}},
		{"Labels.Create", "waroom: create service label:", func(c *Client) error {
			_, err := c.Labels.Create(ctx, CreateServiceLabelReq{Name: "label"}, CreateServiceLabelParams{})
			return err
		}},
		{"Labels.Update", "waroom: update service label:", func(c *Client) error {
			_, err := c.Labels.Update(ctx, UpdateServiceLabelReq{}, UpdateServiceLabelParams{})
			return err
		}},
		{"Labels.Delete", "waroom: delete service label:", func(c *Client) error {
			return c.Labels.Delete(ctx, DeleteServiceLabelParams{})
		}},
		{"Labels.UpdateIncidentLabels", "waroom: update incident labels:", func(c *Client) error {
			_, err := c.Labels.UpdateIncidentLabels(ctx, UpdateIncidentLabelsReq{}, UpdateIncidentLabelsParams{})
			return err
		}},
		{"OnCallEscalationPolicies.Create", "waroom: create on-call escalation policy:", func(c *Client) error {
			_, err := c.OnCallEscalationPolicies.Create(ctx, CreateOnCallEscalationPolicyReq{TimeSlots: []CreateOnCallEscalationPolicyTimeSlot{{DayOfWeek: 1, StartTime: "09:00", EndTime: "18:00"}}})
			return err
		}},
		{"OnCallEscalationPolicies.Update", "waroom: update on-call escalation policy:", func(c *Client) error {
			_, err := c.OnCallEscalationPolicies.Update(ctx, UpdateOnCallEscalationPolicyReq{}, UpdateOnCallEscalationPolicyParams{})
			return err
		}},
		{"OnCallEscalationPolicies.Delete", "waroom: delete on-call escalation policy:", func(c *Client) error {
			return c.OnCallEscalationPolicies.Delete(ctx, DeleteOnCallEscalationPolicyParams{})
		}},
		{"OnCallTeams.Create", "waroom: create on-call team:", func(c *Client) error {
			_, err := c.OnCallTeams.Create(ctx, CreateOnCallTeamReq{})
			return err
		}},
		{"OnCallTeams.Update", "waroom: update on-call team:", func(c *Client) error {
			_, err := c.OnCallTeams.Update(ctx, UpdateOnCallTeamReq{}, UpdateOnCallTeamParams{})
			return err
		}},
		{"OnCallTeams.Delete", "waroom: delete on-call team:", func(c *Client) error {
			return c.OnCallTeams.Delete(ctx, DeleteOnCallTeamParams{})
		}},
		{"OnCallTeams.UpdateRotationOrder", "waroom: reorder on-call team rotations:", func(c *Client) error {
			_, err := c.OnCallTeams.UpdateRotationOrder(ctx, UpdateOnCallRotationOrderReq{RotationUuids: []uuid.UUID{}}, UpdateOnCallRotationOrderParams{})
			return err
		}},
		{"OnCallRotations.Create", "waroom: create on-call rotation:", func(c *Client) error {
			_, err := c.OnCallRotations.Create(ctx, CreateOnCallRotationReq{}, CreateOnCallRotationParams{})
			return err
		}},
		{"OnCallRotations.Update", "waroom: update on-call rotation:", func(c *Client) error {
			_, err := c.OnCallRotations.Update(ctx, UpdateOnCallRotationReq{}, UpdateOnCallRotationParams{})
			return err
		}},
		{"OnCallRotations.Delete", "waroom: delete on-call rotation:", func(c *Client) error {
			return c.OnCallRotations.Delete(ctx, DeleteOnCallRotationParams{})
		}},
		{"OnCallTriggers.Create", "waroom: create on-call trigger:", func(c *Client) error {
			_, err := c.OnCallTriggers.Create(ctx, newCreateOnCallTriggerReq())
			return err
		}},
		{"OnCallTriggers.Update", "waroom: update on-call trigger:", func(c *Client) error {
			_, err := c.OnCallTriggers.Update(ctx, UpdateOnCallTriggerReq{}, UpdateOnCallTriggerParams{})
			return err
		}},
		{"OnCallTriggers.Delete", "waroom: delete on-call trigger:", func(c *Client) error {
			return c.OnCallTriggers.Delete(ctx, DeleteOnCallTriggerParams{})
		}},
		{"OnCallUserAbsences.Create", "waroom: create on-call user absence:", func(c *Client) error {
			_, err := c.OnCallUserAbsences.Create(ctx, CreateOnCallUserAbsenceReq{}, CreateOnCallUserAbsenceParams{})
			return err
		}},
		{"OnCallUserAbsences.Update", "waroom: update on-call user absence:", func(c *Client) error {
			_, err := c.OnCallUserAbsences.Update(ctx, UpdateOnCallUserAbsenceReq{}, UpdateOnCallUserAbsenceParams{})
			return err
		}},
		{"OnCallUserAbsences.Delete", "waroom: delete on-call user absence:", func(c *Client) error {
			return c.OnCallUserAbsences.Delete(ctx, DeleteOnCallUserAbsenceParams{})
		}},
		{"Postmortems.Create", "waroom: create postmortem:", func(c *Client) error {
			_, err := c.Postmortems.Create(ctx, CreatePostmortemReq{Title: "title"})
			return err
		}},
		{"Postmortems.Update", "waroom: update postmortem:", func(c *Client) error {
			_, err := c.Postmortems.Update(ctx, UpdatePostmortemReq{}, UpdatePostmortemParams{})
			return err
		}},
		{"Postmortems.Delete", "waroom: delete postmortem:", func(c *Client) error {
			return c.Postmortems.Delete(ctx, DeletePostmortemParams{})
		}},
		{"Postmortems.UpdateTemplate", "waroom: update default postmortem template:", func(c *Client) error {
			_, err := c.Postmortems.UpdateTemplate(ctx, UpdatePostmortemTemplateReq{})
			return err
		}},
		{"PostmortemTemplates.Create", "waroom: create postmortem template:", func(c *Client) error {
			_, err := c.PostmortemTemplates.Create(ctx, CreatePostmortemTemplateReq{})
			return err
		}},
		{"PostmortemTemplates.Update", "waroom: update postmortem template:", func(c *Client) error {
			_, err := c.PostmortemTemplates.Update(ctx, UpdatePostmortemTemplateByUuidReq{}, UpdatePostmortemTemplateByUuidParams{})
			return err
		}},
		{"PostmortemTemplates.Delete", "waroom: delete postmortem template:", func(c *Client) error {
			return c.PostmortemTemplates.Delete(ctx, DeletePostmortemTemplateByUuidParams{})
		}},
		{"Runbooks.Create", "waroom: create runbook:", func(c *Client) error {
			_, err := c.Runbooks.Create(ctx, CreateRunbookReq{Namespace: "/namespace"})
			return err
		}},
		{"Runbooks.Update", "waroom: update runbook:", func(c *Client) error {
			_, err := c.Runbooks.Update(ctx, UpdateRunbookReq{}, UpdateRunbookParams{})
			return err
		}},
		{"Runbooks.Delete", "waroom: delete runbook:", func(c *Client) error {
			return c.Runbooks.Delete(ctx, DeleteRunbookParams{})
		}},
		{"RunbookRules.Create", "waroom: create service runbook rule:", func(c *Client) error {
			_, err := c.RunbookRules.Create(ctx, CreateRunbookRuleReq{Target: gen.CreateServiceRunbookRuleReqRunbookRuleTargetTitle}, CreateServiceRunbookRuleParams{})
			return err
		}},
		{"RunbookRules.Update", "waroom: update service runbook rule:", func(c *Client) error {
			_, err := c.RunbookRules.Update(ctx, UpdateRunbookRuleReq{}, UpdateServiceRunbookRuleParams{})
			return err
		}},
		{"RunbookRules.Delete", "waroom: delete service runbook rule:", func(c *Client) error {
			return c.RunbookRules.Delete(ctx, DeleteServiceRunbookRuleParams{})
		}},
		{"Services.Create", "waroom: create service:", func(c *Client) error {
			_, err := c.Services.Create(ctx, CreateServiceReq{Name: "service"})
			return err
		}},
		{"Services.Delete", "waroom: delete service:", func(c *Client) error {
			return c.Services.Delete(ctx, DeleteServiceParams{})
		}},
		{"Services.UpdateIncidentService", "waroom: update incident service:", func(c *Client) error {
			_, err := c.Services.UpdateIncidentService(ctx, UpdateIncidentServiceReq{}, UpdateIncidentServiceParams{})
			return err
		}},
		{"Services.UpdateArchitectureContext", "waroom: update service architecture context:", func(c *Client) error {
			_, err := c.Services.UpdateArchitectureContext(ctx, UpdateArchitectureContextReq{}, UpdateServiceArchitectureContextParams{})
			return err
		}},
		{"Services.PutNotificationSlackChannel", "waroom: put service notification slack channel:", func(c *Client) error {
			_, err := c.Services.PutNotificationSlackChannel(ctx, PutNotificationSlackChannelReq{}, PutServiceNotificationSlackChannelParams{})
			return err
		}},
		{"Services.DeleteNotificationSlackChannel", "waroom: delete service notification slack channel:", func(c *Client) error {
			return c.Services.DeleteNotificationSlackChannel(ctx, DeleteServiceNotificationSlackChannelParams{})
		}},
		{"Services.UpdateIncidentDocumentTemplate", "waroom: update incident document template:", func(c *Client) error {
			_, err := c.Services.UpdateIncidentDocumentTemplate(ctx, UpdateIncidentDocumentTemplateReq{}, UpdateIncidentDocumentTemplateParams{})
			return err
		}},
		{"Services.DeleteIncidentDocumentTemplate", "waroom: delete incident document template:", func(c *Client) error {
			return c.Services.DeleteIncidentDocumentTemplate(ctx, DeleteIncidentDocumentTemplateParams{})
		}},
		{"Users.Invite", "waroom: invite users:", func(c *Client) error {
			_, err := c.Users.Invite(ctx, InviteUsersReq{Emails: []string{"user@example.com"}})
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/", testutil.ForbiddenHandler(t))

			client, cleanup := testutil.SetupTestClient(t, mux, func(baseURL string) (*Client, error) {
				return NewClient(context.Background(), WithAPIKey("test-api-key"), WithBaseURL(baseURL))
			})
			defer cleanup()

			err := tt.call(client)

			require.Error(t, err)
			assertAPIError(t, err, wantAPIErr, tt.wantPrefix)
		})
	}
}
