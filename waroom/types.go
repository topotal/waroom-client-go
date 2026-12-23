package waroom

import (
	"time"

	"github.com/google/uuid"

	gen "github.com/topotal/waroom-client-go/internal/ogen"
)

// Generateした型から Exposeする型だけ書いていく

// General
type OptString = gen.OptString
type OptDateTime = gen.OptDateTime
type OptInt = gen.OptInt
type OptNilInt = gen.OptNilInt
type OptNilString = gen.OptNilString
type OptBool = gen.OptBool
type OptUUID = gen.OptUUID

func NewOptString(v string) OptString        { return gen.NewOptString(v) }
func NewOptDateTime(v time.Time) OptDateTime { return gen.NewOptDateTime(v) }
func NewOptInt(v int) OptInt                 { return gen.NewOptInt(v) }
// NewOptNilInt returns a new OptNilInt with the value set to v.
func NewOptNilInt(v int) OptNilInt          { return gen.NewOptNilInt(v) }
// Deprecated: use NewOptNilInt. Kept so existing callers keep compiling.
func NewOptNillInt(v int) OptNilInt          { return NewOptNilInt(v) }
func NewOptNilString(v string) OptNilString  { return gen.NewOptNilString(v) }
func NewOptBool(v bool) OptBool              { return gen.NewOptBool(v) }
func NewOptUUID(v uuid.UUID) OptUUID         { return gen.NewOptUUID(v) }

// 新specはcomponents/schemasを持たずレスポンススキーマが全てインライン定義のため、
// 一覧と単体取得で別の生成型になる
type Incident = gen.GetIncidentOK
type IncidentListItem = gen.ListIncidentsOKIncidentsItem
type IncidentLabel = gen.GetIncidentOKLabelsItem
type UpdatedIncidentLabel = gen.UpdateIncidentLabelsOKLabelsItem
type IncidentMetrics = gen.GetIncidentOKMetrics
type ListIncidentsParams = gen.ListIncidentsParams

type Label = gen.ListServiceLabelsOKLabelsItem
type CreatedLabel = gen.CreateServiceLabelCreatedLabel
type UpdatedLabel = gen.UpdateServiceLabelOKLabel
type Service = gen.ListServicesOKServicesItem
type CreatedService = gen.CreateServiceCreatedService
type CreateServiceReq = gen.CreateServiceReqService
type DeleteServiceParams = gen.DeleteServiceParams

// ListServicesParams は新specでクエリパラメータが無くなったため空
type ListServicesParams struct{}
type ListServiceLabelsParams = gen.ListServiceLabelsParams

type CreateServiceLabelParams = gen.CreateServiceLabelParams
type CreateServiceLabelReq = gen.CreateServiceLabelReqLabel

type UpdateServiceLabelParams = gen.UpdateServiceLabelParams
type UpdateServiceLabelReq = gen.UpdateServiceLabelReqLabel
type DeleteServiceLabelParams = gen.DeleteServiceLabelParams

type User = gen.ListUsersOKUsersItem
type UserDetail = gen.GetUserOKUser
type InvitedUser = gen.InviteUsersAcceptedUsersItem
type InviteUsersReq = gen.InviteUsersReqInvitation
type ListUsersParams = gen.ListUsersParams
type GetUserParams = gen.GetUserParams

type Runbook = gen.GetRunbookOKRunbook
type RunbookListItem = gen.ListRunbooksOKRunbooksItem
type CreatedRunbook = gen.CreateRunbookCreatedRunbook
type UpdatedRunbook = gen.UpdateRunbookOKRunbook
type CreateRunbookReq = gen.CreateRunbookReqRunbook
type UpdateRunbookReq = gen.UpdateRunbookReqRunbook
type ListRunbooksParams = gen.ListRunbooksParams
type GetRunbookParams = gen.GetRunbookParams
type UpdateRunbookParams = gen.UpdateRunbookParams
type DeleteRunbookParams = gen.DeleteRunbookParams

type RunbookRuleListItem = gen.ListServiceRunbookRulesOKRunbookRulesItem
type CreatedRunbookRule = gen.CreateServiceRunbookRuleCreated
type UpdatedRunbookRule = gen.UpdateServiceRunbookRuleOK
type CreateRunbookRuleReq = gen.CreateServiceRunbookRuleReqRunbookRule
type UpdateRunbookRuleReq = gen.UpdateServiceRunbookRuleReqRunbookRule
type ListServiceRunbookRulesParams = gen.ListServiceRunbookRulesParams
type CreateServiceRunbookRuleParams = gen.CreateServiceRunbookRuleParams
type UpdateServiceRunbookRuleParams = gen.UpdateServiceRunbookRuleParams
type DeleteServiceRunbookRuleParams = gen.DeleteServiceRunbookRuleParams

type WebhookConfigurationListItem = gen.ListServiceWebhookConfigurationsOKWebhookConfigurationsItem
type WebhookConfiguration = gen.GetServiceWebhookConfigurationOKWebhookConfiguration
type ListServiceWebhookConfigurationsParams = gen.ListServiceWebhookConfigurationsParams
type GetServiceWebhookConfigurationParams = gen.GetServiceWebhookConfigurationParams

type PostmortemListItem = gen.ListPostmortemsOKPostmortemsItem
type Postmortem = gen.GetPostmortemOKPostmortem
type CreatedPostmortem = gen.CreatePostmortemOK
type UpdatedPostmortem = gen.UpdatePostmortemOKPostmortem
type CreatePostmortemReq = gen.CreatePostmortemReq
type UpdatePostmortemReq = gen.UpdatePostmortemReq
type PostmortemDefaultTemplate = gen.GetPostmortemTemplateOK
type UpdatedPostmortemDefaultTemplate = gen.UpdatePostmortemTemplateOK
type UpdatePostmortemTemplateReq = gen.UpdatePostmortemTemplateReq
type ListPostmortemsParams = gen.ListPostmortemsParams
type GetPostmortemParams = gen.GetPostmortemParams
type UpdatePostmortemParams = gen.UpdatePostmortemParams
type DeletePostmortemParams = gen.DeletePostmortemParams

type PostmortemTemplateListItem = gen.ListPostmortemTemplatesOKPostmortemTemplatesItem
type PostmortemTemplate = gen.GetPostmortemTemplateByUuidOKPostmortemTemplate
type CreatedPostmortemTemplate = gen.CreatePostmortemTemplateCreatedPostmortemTemplate
type UpdatedPostmortemTemplate = gen.UpdatePostmortemTemplateByUuidOKPostmortemTemplate
type CreatePostmortemTemplateReq = gen.CreatePostmortemTemplateReqPostmortemTemplate
type UpdatePostmortemTemplateByUuidReq = gen.UpdatePostmortemTemplateByUuidReqPostmortemTemplate
type ListPostmortemTemplatesParams = gen.ListPostmortemTemplatesParams
type GetPostmortemTemplateByUuidParams = gen.GetPostmortemTemplateByUuidParams
type UpdatePostmortemTemplateByUuidParams = gen.UpdatePostmortemTemplateByUuidParams
type DeletePostmortemTemplateByUuidParams = gen.DeletePostmortemTemplateByUuidParams

type ActionItemListItem = gen.ListIncidentActionItemsOKActionItemsItem
type ActionItem = gen.GetIncidentActionItemOKActionItem
type CreatedActionItem = gen.CreateIncidentActionItemCreatedActionItem
type CreateActionItemReq = gen.CreateIncidentActionItemReqActionItem
type UpdatedActionItem = gen.UpdateIncidentActionItemOKActionItem
type UpdateActionItemReq = gen.UpdateIncidentActionItemReqActionItem
type ListIncidentActionItemsParams = gen.ListIncidentActionItemsParams
type CreateIncidentActionItemParams = gen.CreateIncidentActionItemParams
type GetIncidentActionItemParams = gen.GetIncidentActionItemParams
type UpdateIncidentActionItemParams = gen.UpdateIncidentActionItemParams
type DeleteIncidentActionItemParams = gen.DeleteIncidentActionItemParams

type IncidentDescriptionTemplate = gen.GetIncidentDescriptionTemplateOK
type UpdatedIncidentDescriptionTemplate = gen.UpdateIncidentDescriptionTemplateOK
type UpdateIncidentDescriptionTemplateReq = gen.UpdateIncidentDescriptionTemplateReqIncidentDescriptionTemplate

type CreatedIncident = gen.CreateIncidentCreated
type UpdatedIncident = gen.UpdateIncidentOK
type IncidentStatus = gen.UpdateIncidentStatusOK
type IncidentSeverity = gen.UpdateIncidentSeverityOK
type IncidentCommander = gen.UpdateIncidentCommanderOK
type IncidentResponders = gen.UpdateIncidentRespondersOK
type IncidentMetricsActivity = gen.CreateIncidentMetricsOK
type CreateIncidentReq = gen.CreateIncidentReqIncident
type UpdateIncidentReq = gen.UpdateIncidentReqIncident
type UpdateIncidentStatusReq = gen.UpdateIncidentStatusReqStatus
type UpdateIncidentSeverityReq = gen.UpdateIncidentSeverityReqSeverity
type UpdateIncidentCommanderReq = gen.UpdateIncidentCommanderReqIncident
type UpdateIncidentRespondersReq = gen.UpdateIncidentRespondersReqIncident
type CreateIncidentMetricsReq = gen.CreateIncidentMetricsReq
type UpdateIncidentParams = gen.UpdateIncidentParams
type DeleteIncidentParams = gen.DeleteIncidentParams
type UpdateIncidentStatusParams = gen.UpdateIncidentStatusParams
type UpdateIncidentSeverityParams = gen.UpdateIncidentSeverityParams
type UpdateIncidentCommanderParams = gen.UpdateIncidentCommanderParams
type UpdateIncidentRespondersParams = gen.UpdateIncidentRespondersParams
type CreateIncidentMetricsParams = gen.CreateIncidentMetricsParams

type IncidentServiceAssignment = gen.UpdateIncidentServiceOK
type ServiceArchitectureContext = gen.GetServiceArchitectureContextOK
type UpdatedServiceArchitectureContext = gen.UpdateServiceArchitectureContextOK
type ServiceNotificationSlackChannel = gen.GetServiceNotificationSlackChannelOK
type UpdatedServiceNotificationSlackChannel = gen.PutServiceNotificationSlackChannelOK
type IncidentDocumentTemplate = gen.GetIncidentDocumentTemplateOK
type UpdatedIncidentDocumentTemplate = gen.UpdateIncidentDocumentTemplateOK
type UpdateIncidentServiceReq = gen.UpdateIncidentServiceReqIncident
type UpdateArchitectureContextReq = gen.UpdateServiceArchitectureContextReqServiceArchitectureContext
type PutNotificationSlackChannelReq = gen.PutServiceNotificationSlackChannelReqServiceNotificationSlackChannel
type UpdateIncidentDocumentTemplateReq = gen.UpdateIncidentDocumentTemplateReqIncidentDocumentTemplate
type UpdateIncidentServiceParams = gen.UpdateIncidentServiceParams
type UpdateIncidentLabelsReq = gen.UpdateIncidentLabelsReq
type UpdateIncidentLabelsParams = gen.UpdateIncidentLabelsParams
type GetServiceArchitectureContextParams = gen.GetServiceArchitectureContextParams
type UpdateServiceArchitectureContextParams = gen.UpdateServiceArchitectureContextParams
type GetServiceNotificationSlackChannelParams = gen.GetServiceNotificationSlackChannelParams
type PutServiceNotificationSlackChannelParams = gen.PutServiceNotificationSlackChannelParams
type DeleteServiceNotificationSlackChannelParams = gen.DeleteServiceNotificationSlackChannelParams
type GetIncidentDocumentTemplateParams = gen.GetIncidentDocumentTemplateParams
type UpdateIncidentDocumentTemplateParams = gen.UpdateIncidentDocumentTemplateParams
type DeleteIncidentDocumentTemplateParams = gen.DeleteIncidentDocumentTemplateParams

type OnCallSessionListItem = gen.ListOnCallSessionsOKSessionsItem
type OnCallSession = gen.GetOnCallSessionOKSession
type OnCallSessionActivity = gen.GetOnCallSessionOKSessionActivitiesItem
type ListOnCallSessionsParams = gen.ListOnCallSessionsParams
type GetOnCallSessionParams = gen.GetOnCallSessionParams

// OnCallSessionStatusFilter is the value of ListOnCallSessionsParams.Status:
// "running", "repeating", "acked", "exhausted" or "cancelled".
type OnCallSessionStatusFilter = gen.ListOnCallSessionsStatus
type OptOnCallSessionStatusFilter = gen.OptListOnCallSessionsStatus

func NewOptOnCallSessionStatusFilter(v OnCallSessionStatusFilter) OptOnCallSessionStatusFilter {
	return gen.NewOptListOnCallSessionsStatus(v)
}

type OnCallTeam = gen.GetOnCallTeamOKTeam
type OnCallTeamListItem = gen.ListOnCallTeamsOKTeamsItem
type CreatedOnCallTeam = gen.CreateOnCallTeamCreatedTeam
type UpdatedOnCallTeam = gen.UpdateOnCallTeamOKTeam
type CreateOnCallTeamReq = gen.CreateOnCallTeamReqTeam
type CreateOnCallTeamRotationReq = gen.CreateOnCallTeamReqTeamRotationsItem
type CreateOnCallTeamParticipantReq = gen.CreateOnCallTeamReqTeamRotationsItemParticipantsItem
type CreateOnCallTeamTimeSlotReq = gen.CreateOnCallTeamReqTeamRotationsItemTimeSlotsItem
type UpdateOnCallTeamReq = gen.UpdateOnCallTeamReqTeam
type UpdateOnCallTeamRotationReq = gen.UpdateOnCallTeamReqTeamRotationsItem
type UpdateOnCallTeamParticipantReq = gen.UpdateOnCallTeamReqTeamRotationsItemParticipantsItem
type UpdateOnCallTeamTimeSlotReq = gen.UpdateOnCallTeamReqTeamRotationsItemTimeSlotsItem
type ListOnCallTeamsParams = gen.ListOnCallTeamsParams
type GetOnCallTeamParams = gen.GetOnCallTeamParams
type UpdateOnCallTeamParams = gen.UpdateOnCallTeamParams
type DeleteOnCallTeamParams = gen.DeleteOnCallTeamParams
type ReorderedOnCallTeam = gen.UpdateOnCallRotationOrderOKTeam
type UpdateOnCallRotationOrderReq = gen.UpdateOnCallRotationOrderReqRotationOrder
type UpdateOnCallRotationOrderParams = gen.UpdateOnCallRotationOrderParams
type OnCallRotation = gen.GetOnCallRotationOKRotation
type CreatedOnCallRotation = gen.CreateOnCallRotationCreatedRotation
type UpdatedOnCallRotation = gen.UpdateOnCallRotationOKRotation
type CreateOnCallRotationReq = gen.CreateOnCallRotationReqRotation
type CreateOnCallRotationParticipantReq = gen.CreateOnCallRotationReqRotationParticipantsItem
type CreateOnCallRotationTimeSlotReq = gen.CreateOnCallRotationReqRotationTimeSlotsItem
type UpdateOnCallRotationReq = gen.UpdateOnCallRotationReqRotation
type UpdateOnCallRotationParticipantReq = gen.UpdateOnCallRotationReqRotationParticipantsItem
type UpdateOnCallRotationTimeSlotReq = gen.UpdateOnCallRotationReqRotationTimeSlotsItem
type GetOnCallRotationParams = gen.GetOnCallRotationParams
type CreateOnCallRotationParams = gen.CreateOnCallRotationParams
type UpdateOnCallRotationParams = gen.UpdateOnCallRotationParams
type DeleteOnCallRotationParams = gen.DeleteOnCallRotationParams
type OnCallEscalationPolicyListItem = gen.ListOnCallEscalationPoliciesOKEscalationPoliciesItem
type OnCallEscalationPolicy = gen.GetOnCallEscalationPolicyOKEscalationPolicy
type CreatedOnCallEscalationPolicy = gen.CreateOnCallEscalationPolicyCreatedEscalationPolicy
type UpdatedOnCallEscalationPolicy = gen.UpdateOnCallEscalationPolicyOKEscalationPolicy
type OnCallEscalationPolicySchedule = gen.GetOnCallEscalationPolicyScheduleOKSchedule
type CreateOnCallEscalationPolicyReq = gen.CreateOnCallEscalationPolicyReqEscalationPolicy
type CreateOnCallEscalationPolicyStep = gen.CreateOnCallEscalationPolicyReqEscalationPolicyStepsItem
type CreateOnCallEscalationPolicyTimeSlot = gen.CreateOnCallEscalationPolicyReqEscalationPolicyTimeSlotsItem
type CreateOnCallEscalationPolicyCallTraversal = gen.CreateOnCallEscalationPolicyReqEscalationPolicyCallTraversal
type CreateOnCallEscalationPolicyStepType = gen.CreateOnCallEscalationPolicyReqEscalationPolicyStepsItemStepType
type UpdateOnCallEscalationPolicyReq = gen.UpdateOnCallEscalationPolicyReqEscalationPolicy
type UpdateOnCallEscalationPolicyStep = gen.UpdateOnCallEscalationPolicyReqEscalationPolicyStepsItem
type UpdateOnCallEscalationPolicyTimeSlot = gen.UpdateOnCallEscalationPolicyReqEscalationPolicyTimeSlotsItem
type UpdateOnCallEscalationPolicyCallTraversal = gen.UpdateOnCallEscalationPolicyReqEscalationPolicyCallTraversal
type UpdateOnCallEscalationPolicyStepType = gen.UpdateOnCallEscalationPolicyReqEscalationPolicyStepsItemStepType
type ListOnCallEscalationPoliciesParams = gen.ListOnCallEscalationPoliciesParams
type GetOnCallEscalationPolicyParams = gen.GetOnCallEscalationPolicyParams
type UpdateOnCallEscalationPolicyParams = gen.UpdateOnCallEscalationPolicyParams
type DeleteOnCallEscalationPolicyParams = gen.DeleteOnCallEscalationPolicyParams
type GetOnCallEscalationPolicyScheduleParams = gen.GetOnCallEscalationPolicyScheduleParams
type OnCallTrigger = gen.GetOnCallTriggerOKTrigger
type OnCallTriggerListItem = gen.ListOnCallTriggersOKTriggersItem
type CreatedOnCallTrigger = gen.CreateOnCallTriggerCreatedTrigger
type UpdatedOnCallTrigger = gen.UpdateOnCallTriggerOKTrigger
type CreateOnCallTriggerReq = gen.CreateOnCallTriggerReqTrigger
type UpdateOnCallTriggerReq = gen.UpdateOnCallTriggerReqTrigger
type CreateOnCallTriggerSeverityFilter = gen.CreateOnCallTriggerReqTriggerSeverityFiltersItem
type CreateOnCallTriggerSourceFilter = gen.CreateOnCallTriggerReqTriggerSourceFiltersItem
type CreateOnCallTriggerEventType = gen.CreateOnCallTriggerReqTriggerEventType
type OptCreateOnCallTriggerEventType = gen.OptCreateOnCallTriggerReqTriggerEventType
type UpdateOnCallTriggerSeverityFilter = gen.UpdateOnCallTriggerReqTriggerSeverityFiltersItem
type UpdateOnCallTriggerSourceFilter = gen.UpdateOnCallTriggerReqTriggerSourceFiltersItem
type UpdateOnCallTriggerEventType = gen.UpdateOnCallTriggerReqTriggerEventType
type OptUpdateOnCallTriggerEventType = gen.OptUpdateOnCallTriggerReqTriggerEventType
type ListOnCallTriggersParams = gen.ListOnCallTriggersParams
type GetOnCallTriggerParams = gen.GetOnCallTriggerParams
type UpdateOnCallTriggerParams = gen.UpdateOnCallTriggerParams
type DeleteOnCallTriggerParams = gen.DeleteOnCallTriggerParams

func NewOptCreateOnCallTriggerEventType(v CreateOnCallTriggerEventType) OptCreateOnCallTriggerEventType {
	return gen.NewOptCreateOnCallTriggerReqTriggerEventType(v)
}

func NewOptUpdateOnCallTriggerEventType(v UpdateOnCallTriggerEventType) OptUpdateOnCallTriggerEventType {
	return gen.NewOptUpdateOnCallTriggerReqTriggerEventType(v)
}

type OnCallUserAbsence = gen.GetOnCallUserAbsenceOKAbsence
type OnCallUserAbsenceListItem = gen.ListOnCallUserAbsencesOKAbsencesItem
type CreatedOnCallUserAbsence = gen.CreateOnCallUserAbsenceCreatedAbsence
type UpdatedOnCallUserAbsence = gen.UpdateOnCallUserAbsenceOKAbsence
type CreateOnCallUserAbsenceReq = gen.CreateOnCallUserAbsenceReqAbsence
type UpdateOnCallUserAbsenceReq = gen.UpdateOnCallUserAbsenceReqAbsence

// The repeat_type enums let callers convert a runtime string, e.g.
// req.RepeatType.SetTo(CreateOnCallUserAbsenceRepeatType(s)).
type CreateOnCallUserAbsenceRepeatType = gen.CreateOnCallUserAbsenceReqAbsenceRepeatType
type UpdateOnCallUserAbsenceRepeatType = gen.UpdateOnCallUserAbsenceReqAbsenceRepeatType
type ListOnCallUserAbsencesParams = gen.ListOnCallUserAbsencesParams
type GetOnCallUserAbsenceParams = gen.GetOnCallUserAbsenceParams
type CreateOnCallUserAbsenceParams = gen.CreateOnCallUserAbsenceParams
type UpdateOnCallUserAbsenceParams = gen.UpdateOnCallUserAbsenceParams
type DeleteOnCallUserAbsenceParams = gen.DeleteOnCallUserAbsenceParams

// TODO: 追加
