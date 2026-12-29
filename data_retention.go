package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// --- An organization's retention periods -------------------------------------

// RetentionKind names one kind of an organization's data that it can give a
// retention period.
type RetentionKind string

// The kinds an organization can set.
const (
	// RetentionFinishedInstances is how many days a completed or cancelled
	// instance stays live before it is archived.
	RetentionFinishedInstances RetentionKind = "finished_instances"
	// RetentionArchivedInstances is how many days an archived instance is
	// kept after it was archived, before it is deleted. At least 365.
	RetentionArchivedInstances RetentionKind = "archived_instances"
	// RetentionArchivedAudit is how many days an archived month of the audit
	// log is kept after it was archived, before it is deleted. At least 365.
	RetentionArchivedAudit RetentionKind = "archived_audit"
	// RetentionVariableSnapshots is how many days the history of a live
	// instance's variables is kept. At least 30.
	RetentionVariableSnapshots RetentionKind = "variable_snapshots"
	// RetentionCompletedJobs is how many days a job that will never run
	// again is kept.
	RetentionCompletedJobs RetentionKind = "completed_jobs"
	// RetentionReadNotifications is how many days a read or cleared
	// notification about no instance is kept. At least 7.
	RetentionReadNotifications RetentionKind = "read_notifications"
	// RetentionUnreadNotifications is how many days an unread notification
	// about no instance is kept. At least 30.
	RetentionUnreadNotifications RetentionKind = "unread_notifications"
)

// RetentionChange is one change to an organization's period for one kind.
type RetentionChange struct {
	ID   string        `json:"id"`
	Kind RetentionKind `json:"kind"`
	// Days is the period: nil follows the installation's setting, 0 keeps
	// the data for ever.
	Days *int `json:"days"`
	// EffectiveAt is when the sweep starts acting on the change: a week
	// after it was made for a shorter period, at once otherwise.
	EffectiveAt time.Time `json:"effective_at"`
	Reason      string    `json:"reason"`
	SetBy       string    `json:"set_by"`
	SetAt       time.Time `json:"set_at"`
}

// RetentionSetting is where one kind stands for the organization.
type RetentionSetting struct {
	Kind RetentionKind `json:"kind"`
	// InForce is the change the sweep acts on now; nil when the organization
	// never set one, and the installation's setting applies.
	InForce *RetentionChange `json:"in_force"`
	// Waiting is a shorter period that has not yet taken effect.
	Waiting *RetentionChange `json:"waiting"`
	// InstallationDays is the installation's period, 0 for keeping for ever.
	InstallationDays int `json:"installation_days"`
	// FloorDays is the shortest period the organization may set.
	FloorDays int `json:"floor_days"`
}

// SetOrganizationRetention gives one kind of the organization's data a period
// of days. 0 keeps it for ever, and nil returns it to the installation's
// setting. Every change is kept, with who made it and the reason.
//
//	days := 400
//	_, err := client.SetOrganizationRetention(ctx, metis.RetentionArchivedInstances, &days, "kept past the yearly audit")
//
// It is an administrator's, of the organization the client is signed in to.
// A change that would remove anything sooner than the period in force takes
// effect a week later, so a mistake can be undone by setting the period again.
func (c *Client) SetOrganizationRetention(ctx context.Context, kind RetentionKind, days *int, reason string) (*RetentionChange, error) {
	if reason == "" {
		return nil, errors.New("metis: SetOrganizationRetention needs a reason, which is kept with the change")
	}
	var out struct {
		Change *RetentionChange `json:"change"`
	}
	// days goes as null rather than being left out: the server refuses a body
	// that does not say.
	err := c.do(ctx, http.MethodPut, organizationRetentionPath+"/"+url.PathEscape(string(kind)),
		map[string]any{"days": days, "reason": reason}, &out)
	if err != nil {
		return nil, err
	}
	return out.Change, nil
}

// OrganizationRetention reads every kind's period for the organization.
func (c *Client) OrganizationRetention(ctx context.Context) ([]RetentionSetting, error) {
	var out struct {
		Settings []RetentionSetting `json:"settings"`
	}
	err := c.do(ctx, http.MethodGet, organizationRetentionPath, nil, &out)
	return out.Settings, err
}

// OrganizationRetentionHistory lists every change to one kind's period,
// newest first.
func (c *Client) OrganizationRetentionHistory(ctx context.Context, kind RetentionKind) ([]RetentionChange, error) {
	var out struct {
		Changes []RetentionChange `json:"changes"`
	}
	err := c.do(ctx, http.MethodGet, organizationRetentionPath+"/"+url.PathEscape(string(kind))+"/history", nil, &out)
	return out.Changes, err
}

const organizationRetentionPath = "/api/v1/organization/retention"

// --- The archived audit log --------------------------------------------------

// AuditArchivePart is one sealed part of the organization's archived audit
// log for one calendar month. A month can have several parts.
type AuditArchivePart struct {
	ID string `json:"id"`
	// Month is the first moment of the month, in UTC.
	Month      time.Time `json:"month"`
	Part       int       `json:"part"`
	ArchivedAt time.Time `json:"archived_at"`

	Entries           int `json:"entries"`
	BatchOperations   int `json:"batch_operations"`
	DeviationRequests int `json:"deviation_requests"`
	// FirstAt and LastAt are when the part's earliest and latest entry,
	// operation or request was made.
	FirstAt time.Time `json:"first_at"`
	LastAt  time.Time `json:"last_at"`
}

// ArchivedAuditEntry is one line of the audit log as it was archived.
type ArchivedAuditEntry struct {
	ID        string         `json:"id"`
	At        time.Time      `json:"created_at"`
	Seq       int64          `json:"seq"`
	Project   ProjectRef     `json:"project_id"`
	Instance  InstanceRef    `json:"instance_id,omitzero"`
	Type      string         `json:"type"`
	NodeID    string         `json:"node_id,omitempty"`
	NodeName  string         `json:"node_name,omitempty"`
	Message   string         `json:"message"`
	Narrative string         `json:"narrative,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	Actor     string         `json:"actor"`
}

// ArchivedBatchOperation is a finished batch operation as it was archived,
// with what came of it on each instance.
type ArchivedBatchOperation struct {
	BatchOperation
	Items []BatchItem `json:"items"`
}

// ArchivedSecondAdministratorRequest is a decided request for a second
// administrator, as it was archived: a step waived on an instance, or a
// migration, and who asked, who decided and what came of it.
type ArchivedSecondAdministratorRequest struct {
	ID       string      `json:"id"`
	Kind     string      `json:"kind"`
	Status   string      `json:"status"`
	Project  ProjectRef  `json:"project_id"`
	Instance InstanceRef `json:"instance_id,omitzero"`
	// Instances is every instance a migration covered.
	Instances      []string       `json:"instances,omitempty"`
	RequestedBy    string         `json:"requested_by"`
	Reason         string         `json:"reason"`
	CreatedAt      time.Time      `json:"created_at"`
	ExpiresAt      time.Time      `json:"expires_at"`
	DecidedBy      string         `json:"decided_by,omitempty"`
	DecisionReason string         `json:"decision_reason,omitempty"`
	DecidedAt      *time.Time     `json:"decided_at,omitempty"`
	SelfApproved   bool           `json:"self_approved"`
	Command        map[string]any `json:"command,omitempty"`
	Plan           map[string]any `json:"plan,omitempty"`
	Outcome        map[string]any `json:"outcome,omitempty"`
}

// AuditArchive is one archived part and everything it keeps.
type AuditArchive struct {
	Part              AuditArchivePart                     `json:"part"`
	Entries           []ArchivedAuditEntry                 `json:"entries"`
	BatchOperations   []ArchivedBatchOperation             `json:"batch_operations"`
	DeviationRequests []ArchivedSecondAdministratorRequest `json:"deviation_requests"`
}

// ListAuditArchive lists the organization's archived parts of the audit log,
// newest month first. The live log keeps the last 13 whole months, or more if
// the installation says so; earlier months are here, and
// [OperationPage.ArchivedBefore] says where the live log begins.
func (c *Client) ListAuditArchive(ctx context.Context) ([]AuditArchivePart, error) {
	var out struct {
		Parts []AuditArchivePart `json:"parts"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/audit/archive", nil, &out)
	return out.Parts, err
}

// OpenAuditArchive reads one archived part: its entries, the batch
// operations it keeps with their results, and the decided requests for a
// second administrator. It is an administrator's, as the live log is.
func (c *Client) OpenAuditArchive(ctx context.Context, partID string) (*AuditArchive, error) {
	var out AuditArchive
	if err := c.do(ctx, http.MethodGet, "/api/v1/audit/archive/"+url.PathEscape(partID), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
