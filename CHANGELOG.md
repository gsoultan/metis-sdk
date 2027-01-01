# Changelog

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); this
project uses [semantic versioning](https://semver.org/spec/v2.0.0.html), and
while the major version is 0 the API may still move.

## [Unreleased]

### Upgrading

- **Personal API keys end.** From the engine release with short-lived
  personal keys, every key stops 30 days after the upgrade at the latest, and
  new ones live as long as the organization allows. A system on a personal
  key needs a new key before then, or an inbox app.
- **`starter` is a variable the engine keeps.** From the engine release
  with person fields, a start, message, signal or task completion that sends
  a variable named `starter` is refused; `StarterVariable` names it.
- **`SendMessage` with an empty correlation key only starts processes.** The
  engine no longer delivers such a message to waiting instances, and refuses
  it when no message start event listens for the name. Pass the instance's
  correlation key to move it on. `SendMessage`'s documentation says so.
- **Script tasks need the engine to opt in.** From the engine release that
  switches them off, deploying a definition with a script task that carries a
  script fails unless the server sets `METIS_FEATURE_SCRIPT_TASKS=true`, and
  `NodeScriptTask` says so. Rewrite such steps as FEEL mappings or a service
  task, or ask the operator to turn the flag on.

### Added

- **Why each task is the person's, and where each organization writes.**
  `ListPersonInbox` lists a project's tasks with `Because`, by task ID:
  `ByName`, or the `Positions` (unit, kind, head, title) the task came through.
  `PersonProject.Email` is where that project's organization writes to them.
  Needs gsoultan/metis#356.
- **An organization's retention periods.** `SetOrganizationRetention`,
  `OrganizationRetention` and `OrganizationRetentionHistory` set and read how
  long the organization keeps each `RetentionKind` of its data, with a reason;
  a shorter period waits a week.
- **The archived audit log.** `ListAuditArchive` and `OpenAuditArchive` read
  the sealed months the engine moves out of the audit log after 13 months,
  with their batch operations and decided requests for a second
  administrator; `OperationPage.ArchivedBefore` says where the live log
  begins.

- **How a shared person was linked, and their positions elsewhere.**
  `OrganizationPerson.Link` (`SharedLink`) is what your organization recorded
  to find somebody shared with it, and who linked them, when and through which
  import; `UnlinkSharedPerson` forgets it. `OrganizationPerson.Elsewhere`
  (`PositionsElsewhere`) lists, for your own people, their positions in each
  organization you share them with. Needs gsoultan/metis#353.

- **Share a whole unit with another organization.** `ShareUnit`, `ListUnitShares`, `AcceptUnitShare` and `EndUnitShare` (with a dry run). Once accepted, everybody in the unit and the units inside it is shared, and the share follows who joins and leaves. `PersonShare.Unit` names the unit a person is shared through. Needs the engine release with unit shares.
- **Inbox apps.** `WithInboxAppKey` and `Client.ActingAs` let one
  organization key work many people's inboxes, naming the person on each call
  (`Metis-Act-As`). Administrators manage them with `CreateInboxApp`,
  `ListInboxApps`, `RotateInboxApp` and `RevokeInboxApp`.
- **Short-lived personal keys.** `PersonAPIKey.ExpiresAt`,
  `CreatePersonAPIKeyFor` for a key of a chosen length, and
  `GetPersonalKeyPolicy` / `SetPersonalKeyPolicy` for an organization's rule.
- **Forwarding a task** to several people and units: `ForwardTask`, and
  `HeldWorkForward` (with `HeldWork.People` and `HeldWork.Units`) when
  deactivating somebody. `HeldTask.OfferedOnly` marks a task offered to that
  person alone, which deactivating now moves too.
- **Units by their own name.** `Unit`, `NewUnit`, `UnitChange`, `UnitMember`,
  `UnitRoleMember`, `UnitRoleHead`, `PeopleScopeUnits`, and `ListUnits`,
  `CreateUnit`, `ChangeUnit`, `DeleteUnit`, `UnitMembers`, `SetUnitPosition`,
  `RemoveUnitMember`, `RenameUnit` and `ForgetUnitFormerName`: the
  organization's groups, by the name the web app now gives them. They call the
  same endpoints, and every group name keeps working.

- **A People import reads one person listed once per position.** From the
  engine release that merges them, rows with the same external ID, or the same
  username without one, are one person with several positions instead of
  duplicates. `CheckedPerson.Lines` names every row of them and
  `CheckedPerson.Positions` where they are placed, the main one first.

- **People imports report people shared from another organization.**
  `PeopleImport.Shared` and `SourceSync.Shared` count the rows that reached
  somebody another organization shares with yours, and `ImportShared` is
  their outcome in a check. `PeopleImport.Linked` and `SourceSync.Linked`
  count the people another project of the organization already had. Both are
  zero on a server from before them.
- **People imports ask before linking somebody shared.** A row with only the
  username or home email of a shared person is `ImportConfirm` in a check,
  with the person it may be in `CheckedPerson.Candidate` (`SharedCandidate`).
  `PeopleSource.Confirmations` (`SharedConfirmation`) answers, and
  `PeopleImport.Confirm` and `SourceSync.Confirm` count the rows left out
  for want of an answer.

- **`OrganizationPerson.ReportsTo`, `.Projects` and `.Fields`.** The
  organization's People list says who each person reports to in their main
  position and which of the organization's projects can give them work, as
  each project's people scope says, and their person field values (such as
  grade) that the caller may read.

- **Person fields on the organization.** `ListOrganizationPersonFields`,
  `SaveOrganizationPersonField` and `DeleteOrganizationPersonField` act on an
  organization's person fields, which all its projects share.
  `PersonField.OrganizationID` says whose field it is. The project calls act
  on the fields of the project's organization. Needs an engine with
  `GET /api/v1/organizations/{id}/person-fields`.

- **Cleaning up People nothing needs.** `ListPersonUsage` lists a
  project's people, each with what still needs them (open tasks, live process
  models and decision tables that name them, people who report to them,
  unfinished runs they started). `CleanUpPeople` removes the named ones that
  nothing needs, checking each again, and says why it kept the rest; at most
  `MaxPeopleCleanUp` a call.

- **Former names.** `RenameOrganizationGroup` (and `GroupChange.Name`)
  renames a unit; its old name, and the old username of a person an import or
  a sync renamed, stay theirs as `FormerNames` on `OrganizationGroup` and
  `OrganizationPerson`, so processes naming them still reach them.
  `ForgetGroupFormerName` and `ForgetPersonFormerName` let one go.
- **Directory placement and syncing one person.** `MapUnit`, `MapTitle`,
  `MapReportsTo` and `MapRoles` name the mapping keys that place people in a
  unit with a title, manager and work roles. `SyncParticipantSource` syncs a
  saved source now and `SyncPersonFromSource` syncs one person; both answer a
  `SourceSync` with `Moved`, `Changes` and `Notes`, which `PeopleImport` now
  carries too. `Participant` gains `Roles`, `DirectoryRoles`, `SyncedFrom`
  and `SyncedAt`, and `PersonPosition` gains `FromDirectory`.
- **Positions and work roles.** `SetOrganizationGroupPosition` sets a
  person's position in a group with a `Position`: role, main, title, whom
  they report to and `ValidFrom`/`ValidUntil`; `SetOrganizationGroupMember`
  still sets the role and main alone. `GroupMember` and the new
  `PersonPosition` on `OrganizationPerson.Positions` carry the title,
  `ReportsTo`, the dates and `Held`. `ListWorkRoles`, `CreateWorkRole`,
  `ChangeWorkRole`, `DeleteWorkRole` and `SetPersonWorkRoles` manage the
  work roles an organization gives its people, listed on
  `OrganizationPerson.Roles`. `MatchTitle`, `MatchRoles` and
  `MatchReportsTo` name the details a rule tests without a person field.
- **A person's work in every project that gives it.** `ListPersonProjects`
  lists the projects that give the signed-in person work (their home
  project, other projects of their organization that picked them, and
  projects of organizations they are shared with), each with its
  organization and `Open` count. `ListPersonProjectTasks` lists one of them.
  A person's `Inbox` now gathers every such project; against an engine
  without the list it reads the home project, as before. Reading, claiming
  and completing a task by ID needed no change.

- **Sharing a person with another organization.** `SharePerson` shares one
  of an organization's people with another organization, which sees them
  only after `AcceptPersonShare`. `ListPersonShares` lists the outgoing and
  incoming shares, and `EndPersonShare` ends one from either side (with a dry
  run that counts the groups and project lists the person leaves).
  `OrganizationPerson.SharedFrom` names a shared person's home organization,
  and their `ProjectID` is empty.

- **`RemoveParticipant`** takes a person off one project's People
  (`DELETE /api/v1/participants/{id}`). From metis v1.1.0 that never deletes
  them: they stay in the organization's People for the other projects. A
  person the project reaches through its people scope is refused as invalid;
  change the scope instead.

- **An organization's people and groups.** `CreateOrganizationGroup` and
  `DeleteOrganizationGroup` make and remove a group for the whole
  organization. `ListOrganizationGroups`,
  `ChangeOrganizationGroup` (nest a group or set its kind),
  `OrganizationGroupMembers`, `SetOrganizationGroupMember` (member or head,
  and the person's main group) and `RemoveOrganizationGroupMember` manage
  divisions, departments and teams for the whole organization.
  `ListOrganizationPeople` pages the organization's people with their groups.
  `FindDuplicatePeople` lists records that are probably one person.
  `MergeOrganizationPeople` folds such records into the one to keep, with a
  dry run that shows what moves and which differing values are lost.
  `DeleteOrganizationPerson` deletes a person from every project at once,
  because removing someone from a project now only takes them off that
  project.

- **Route a step by group.** `MatchGroup` and `MatchGroupRole` conditions
  with `MatchInGroup`, `MatchInOrInside`, `MatchHeadOf` and
  `MatchHeadOfStarters` name people by the organization's groups, such as the
  head of the starter's division.

- **`GetPeopleScope` and `SetPeopleScope`** read and change which of the
  organization's people a project can give work to: `PeopleScopeEveryone`,
  `PeopleScopeGroups` (chosen groups and the groups inside them, plus people
  chosen by name) or `PeopleScopePicked`. `SetPeopleScope` with `dryRun`
  changes nothing and returns a `PeopleScopeImpact`: people reached before and
  after, who would be let in and left out, and the open tasks of those left
  out. Needs the engine release with `GET /api/v1/participants/scope`.

- **People routing, phase 2.** `PeopleMatch` takes `Rules` in order (each
  with `When` request conditions and `Where`), `Pick`, `Team`,
  `EscalateAfter` and `SkipAway`; conditions take `To` for `MatchBetween`
  and `Levels` for a manager further up. New tests `MatchAbove`,
  `MatchBelow`, `MatchBetween` and `MatchFromVariable`. `PreviewMatch` tries
  a match, `WhoWouldGet` says who a later step would go to, and
  `OfferTaskAgain` offers an open task to whoever its rule finds now.
  `HeldWorkOfferAgain` does that when deactivating somebody, and
  `SetParticipantTeamsMovingWork` when they leave a team.
  `SetParticipantAway` marks somebody away (`Participant.Away`).
  `Managers` and `Reports` read the reporting chain. Person fields gain
  `PersonFieldNumber` and `Visibility`, and `AuditEntry` its `Data`. These
  need the engine release with gsoultan/metis#318.

- **Process drafts.** `ListProcessDrafts`, `GetProcessDraft`,
  `SaveProcessDraft` and `DeleteProcessDraft` (and the same on
  `ProjectCalls`) read and write the designer's saved, undeployed work on a
  process. Saves carry the revision they were read at, and a save over newer
  work is refused with a 409 that the new `IsConflict` reports. Needs an engine
  with migration 69.

- **A person's teams.** `Participant.Groups` lists the teams somebody is in,
  and `SetParticipantTeams` sets them: teams left out are left, new ones are
  created, and an empty list is no teams. Needs an engine with
  `PUT /api/v1/participants/{id}/groups`.

- **The platform team.** A metis installation is run, above every
  organization, by its owner and the super administrators the owner adds.
  `PlatformStanding` says what the signed-in account is on the platform;
  `ListPlatformTeam` lists the team, the owner first. The owner adds and
  removes super administrators with `AddSuperAdmin` and `RemoveSuperAdmin`,
  and hands the ownership on with `OfferPlatformOwnership`, which the super
  administrator takes up with `AcceptPlatformOwnership`;
  `WithdrawPlatformOwnershipOffer` withdraws the offer. Needs a metis server
  with `/api/v1/platform/team`.

- **Suspending an organization.** `ListPlatformOrganizations` lists every
  organization as the platform team sees it, with `Suspended()` and who
  suspended it and why. `SuspendOrganization` closes one, with a reason, and
  pauses its processes; `ReactivateOrganization` opens it again and what
  waited runs. A worker can still finish a task it holds in a suspended
  organization, and fetches nothing new there. Needs a metis server with
  `/api/v1/platform/organizations`.

- **The platform overview.** `PlatformOverview` reads the platform team's
  landing page: the servers that reported in, each database's size and
  connections, the background jobs waiting and running, and each
  organization's members, administrators, projects, running processes and
  waiting tasks. Needs a metis server with `/api/v1/platform/overview`.

- **Running organizations from Global.** `CreatePlatformOrganization` makes
  an organization with its first administrator, an account that exists or a
  new one (`OrganizationAdministrator`); the caller does not join it.
  `AddOrganizationAdministrator` makes an account an administrator of any
  organization, and its other administrators are told.
  `DeletePlatformOrganization` deletes a suspended organization that has no
  project left, given its name as typed. Needs a metis server with
  `/api/v1/platform/organizations/{id}/administrators`.

- **Working in an organization as the platform team.** A team member belongs
  to no organization it did not join. `AssignToOrganization` lets them into
  one with a role, a reason and an end (7 days unless chosen, at most 90);
  `EndAssignment` ends it early; `ListMyAssignments` lists the open ones.
  `ListOrganizationAssignments` (the team) and `ListPlatformAccess` (the
  organization's administrators) read who was let in. Needs a metis server
  with `/api/v1/platform/assignments`.

- **Global.** `CreateSuperAdmin` creates an account in no organization and
  makes it a super administrator: it reaches every platform page with no
  organization and no role. Needs a metis server with
  `/api/v1/platform/team/accounts`.

- **Person fields, and who started a run.** `ListPersonFields`,
  `SavePersonField` and `DeletePersonField` manage the facts a project keeps
  about its People (text, choice, yes/no or person); `SetParticipantFields`
  sets a person's values and `Participant.Fields` reads them. An import maps
  a column to a field as `field.<key>`. `Instance.StartedBy` and
  `Instance.Starter()` read who started a run, as the run recorded them.
  Needs an engine with `GET /api/v1/person-fields`.

- **People who match.** `PeopleMatch` and `MatchCondition` describe who a
  user task is offered to by their person fields (`MatchIs`, `MatchOneOf`,
  `MatchAtLeast`, `MatchSameAsStarter`, `MatchSameAsPerson`, `MatchIsYes`,
  `MatchIsNo`), read at start or now (`StarterAtStart`, `StarterNow`).
  `PeopleMatch.Element()` writes the `<metis:match>` a step carries in BPMN,
  and `Assignment.Match` reads it back from a diagram. Needs an engine with
  people matching.

- **Grule rules import.** `ImportGruleRules` turns Grule rule files (`.grl` or
  Grule's JSON rules) into decision tables in a project, and with
  `GruleDeploy()` deploys a process that runs them. `GrulePreview()` reports on
  every rule and stores nothing; `Skipped()` lists the rules left out, with the
  reason. Needs an engine with `POST /api/v1/decisions/import/grule`.
- **People under your own user ids.** `Participant.ExternalID`;
  `ImportPeople` and `CheckPeopleImport` with a `PeopleSource` (an endpoint or
  a database query, a field `Mapping`, and `MoveOpenTasks` for renames), and
  `FindParticipantByExternalID`. On a project: `People().Import`,
  `People().CheckImport` and `People().ByExternalID`.
- **People a page at a time.** `ListParticipantsPage` returns one page of a
  project's People, alphabetically by username, with a `PageInfo` saying how
  many there are in all, and searches usernames, display names and emails on
  the server. Also on `client.Project(id).People()` as `Page`. Needs a metis
  server that pages `GET /api/v1/participants`; an older one answers everybody
  and a nil `PageInfo`.
- **A process's scheduled starts.** `GetStartSchedule` says whether a process
  starts on a schedule, when its next run is due, whether the schedule is
  paused, and the last failure if a scheduled start is failing.
  `PauseStartSchedule` stops the scheduled starts and `ResumeStartSchedule`
  lets them carry on from the next scheduled time; nothing is started for the
  times that passed while paused. Also on `client.Project(id)` as
  `StartSchedule`, `PauseStartSchedule` and `ResumeStartSchedule`. Needs a
  metis server with `GET /api/v1/definitions/start-schedule`.

### Changed

- **A promotion is checked where it is cut.** `CutPromotion` is refused, as
  `IsInvalid`, when a carried decision fails its own tests or a carried
  process fails a saved simulation case on the server it is cut on. What
  passed is on `Promotion.Checked` (`At`, `DecisionTests`, `SimulationCases`).
  It is nil for a promotion cut by an engine before
  [gsoultan/metis#266](https://github.com/gsoultan/metis/pull/266).

### Fixed

- **A base address ending in `/api/v1` works.** `NewClient("https://bpm.example.com/api/v1")`
  used to send every call to `/api/v1/api/v1/…` and get a 404. That is the
  address the web app's SDK page put in its Go snippets; the trailing `/api/v1`
  is now dropped.

### Documentation

- **A start that misses a required input is refused.** A start step can now
  declare the variables a run must be started with. `StartProcess`, and a
  message or signal that starts a process, answer 400 (`IsInvalid`) naming each
  input that is missing or of the wrong kind, and start nothing. Nothing in the
  SDK's calls changes; the doc comment and the README say what to expect.
- **Where to point the client.** The README says which of the engine
  ([gsoultan/metis](https://github.com/gsoultan/metis)) and the web app in
  front of it ([gsoultan/metis-server](https://github.com/gsoultan/metis-server))
  the client can use, and what is the engine's alone: webhook deliveries, and
  `METIS_TRUSTED_PROXIES` for callers that come through metis-server.
- `examples/approvals/run.sh` no longer builds a UI inside the metis checkout,
  which has none since the web app moved to metis-server.

### Added

- **Staging's live note.** `LiveNote` reads an environment's signed note that
  a promotion went live there, and `AttachLiveNote` attaches it to the same
  promotion staged in production, which can require it before going live.
  `Promotion.LiveNote` shows an attached note. Needs an engine with
  [gsoultan/metis#268](https://github.com/gsoultan/metis/pull/268).
- **Signing in where the server asks for a code.** Against a Metis that
  requires staff to use an authenticator app, `Login` with a correct password
  answers a `*SecondFactorError` (it matches `ErrSecondFactorRequired`) and
  keeps no token. `LoginWithCode` takes its `Challenge` and the app's code, or
  a recovery code, and stores the session. Before, such a server's answer
  surfaced as "login answered without a token". Needs a metis server with
  `POST /api/v1/login/code` (gsoultan/metis#261).
- **Moving requests to a changed approval line.** `Approvals.Behind` lists
  the open requests still on a line's older versions, with who each waits on
  and the migration preview. `Approvals.Move` moves all of them or the ones
  chosen to the live version, where a moved step goes to the new line's
  approvers. A request metis cannot move safely is named in `Left`, with why.
  An administrator's. Needs a metis server with
  `GET /api/v1/projects/{id}/approval-lines/{key}/behind`.
- **`client.Project(id)`.** The calls on one project with its ID given once:
  `Import`, `Release`, `Start`, `StartOnce`, `StartAndWait`, `SendMessage`,
  `Broadcast`, `Decide`, `Simulate`, `Versions`, `LiveVersions`, `Promote`,
  `Schedule`, `CancelSchedule`, `RetryFailed`, `Approvals()`, and `People()`
  with `List`, `HeldTasks`, `Deactivate`, `Activate` and `Stranded`.
- **One set of task calls for Users and People.** After `LoginPerson`, or
  with a person's API key given by the new `WithPersonToken`, `Inbox`,
  `GetTask`, `ClaimTask`, `UnclaimTask` and `CompleteTask` work as the person.
- **Approval lines without BPMN.** `c.Approvals(projectID)` defines a line
  as data (`Define`, `Line`) and runs requests on it: `Submit`, `List`, `Get`,
  and `Approve`, `Reject`, `Revise`, `Resubmit` and `Withdraw` on a task. An
  `ApprovalRequest` says each step's state, who it waits on (`Waiting()`) and
  the whole trail. `UserTask.ApprovalStep()` names the step a task is. Needs a
  metis server with `POST /api/v1/projects/{id}/approval-lines`.
- **One inbox.** `Inbox` returns the open tasks the signed-in user holds or
  may take, without duplicates, oldest first.
- **Users and groups.** `ListOrganizations`, `ListAccounts`, `ListGroups`,
  `CreateAccount`, `CreateGroup` and `AddToGroup`, plus `EnsureAccount` and
  `EnsureGroup`, which create only what is missing, so a seed can run twice.

- **Deactivating and reactivating people.** `SetParticipantActive` stops a
  person of a project signing in and getting work, and settles the tasks they
  hold: handed to one account (`HeldWorkHandOver`), put back on offer
  (`HeldWorkRelease`) or kept (`HeldWorkKeep`, then listed by
  `ListStrandedTasks`). Reactivating moves nothing back. `ListHeldTasks` lists
  what a person holds and `ListParticipants` lists a project's People. Needs a
  metis server with `PUT /api/v1/participants/{id}/active`.
- **Tasks nobody can act on.** `ListStrandedTasks` lists a project's open
  tasks whose holder left or was deactivated, or that are offered only to
  people and groups with nobody left who can take them, with why each name
  cannot act. Hand one over with `AssignTask`. Needs a metis server with
  `GET /api/v1/participants/stranded-tasks`.
- **A web sample, `examples/approvals`.** An expense approval with a Go
  backend that uses only this SDK and a React UI showing each request's
  approval line, with Submit, Approve, Revise and Reject on the steps
  themselves. Its process has one of each kind of task metis runs. Needs a
  metis server whose BPMN import keeps service task addresses, decision
  references and task forms.
- **Promotions between environments.** `CutPromotion`, `ImportPromotion`,
  `ApprovePromotion`, `GoLive`, `RollBackPromotion`, `GetPromotion` and
  `ListPromotions` move tested process and decision versions from
  development to production together; `ExportPromotion` and
  `ImportPromotionFile` carry one between installations as a signed file.
  Needs a server with the releases routes.
- **People.** The members of a project's own directory sign in and work their
  tasks through routes of their own, and the client now reaches them.
  `LoginPerson` signs a person in to their project and keeps the token, as
  `Login` does for a User; `CurrentPerson` says who it is. `ListPersonTasks`,
  `GetPersonTask`, `ClaimPersonTask`, `ReleasePersonTask` and
  `CompletePersonTask` work the person's tasks, acting as the token and never
  as anybody a request names.
- **A person's API keys.** `CreatePersonAPIKey` makes one for a system of the
  person's own and returns its token, shown that once; pass it to `WithToken`
  and the client works the person's tasks. `ListPersonAPIKeys` and
  `RevokePersonAPIKey` manage them. Only a sign-in can make, list or revoke a
  key; a key cannot.
- **Task links.** `ReadTaskLink` shows the task a mailed link is for without
  changing anything, and `CompleteByTaskLink` completes it as the link's
  person. The link's token travels in the body, out of access logs.

All of it needs a Metis server newer than v0.5.0 with People sign-in switched
on (`METIS_PEOPLE_TOKEN_KEY`).

### Changed

- **A completion must answer the form's required fields.** From the metis
  release after v0.7.4, `CompleteTask`, `CompleteTaskSafely` and
  `ClaimAndComplete` are refused with a 400 (`IsInvalid`) when the variables
  leave a required field of the task's form out, null or empty. The error
  names the fields and the task stays open. `false` and `0` count as answers.
  Code that completes an approval with `nil` variables now has to send the
  decision.

## [0.3.0] — 2026-10-23

Brings the client up to what Metis has gained since v0.5.0. Everything here
needs a server newer than **v0.5.0**; against v0.5.0 and earlier the new calls
answer `IsNotFound`, and the README's compatibility table says what each of the
rest does. Nothing that worked against an older server stops working.

Some additions reach routes the server has had for longer, and say so in
their entries.

Code written against v0.2.0 needs changes in one place: where a response
named another object by ID, it now holds a typed reference. See **Changed**.

### Added

- **Business keys.** `StartProcess` takes `WithBusinessKey("ORDER-4411")`, and
  `ListInstancesOptions.BusinessKey` finds the instances started for one case.
  `Instance.BusinessKey` carries it. A server that ignores the filter lists
  every instance, so the answer is checked and `ErrFilterUnsupported` returned
  instead, as for the task listing's instance filter.
- **`WithVersion`** starts a deployed version other than the latest, and
  `ListInstancesOptions` filters by `Status`, `DefinitionID` and
  `NeedsAttention`, which the server has long read and the SDK never sent.
- **Workers say what they are.** Every fetch carries `worker_version`:
  `WorkerOptions.Version`, or `metis-sdk/` and the SDK's version read from the
  build. `FetchAndLock` takes `WithWorkerVersion`. Control characters are
  dropped and the version cut to 64 characters, since the server refuses the
  whole fetch over either. **`ListExternalTaskWorkers`** lists each topic with
  its workers, and marks a topic with work waiting and no live worker
  `Unserved`.
- **Simulation.** `Simulate` and `SimulateBatch` run a deployed version, a
  draft (`Definition` or `BPMNXML`), or a replay of a real instance
  (`ReplayInstanceID`, with `SimulationRun.Replay` saying where the two went
  apart). Saved cases: `ListSimulationCases`, `CreateSimulationCase`,
  `UpdateSimulationCase`, `DeleteSimulationCase`, and
  **`RunSimulationCases`**, which runs every case of a process against a
  version or a draft and checks each against what it expects, with the misses
  in the designer's words (`SimulationExpectation.Check`).
- **Outgoing webhooks.** `CreateOutgoingWebhook` (its secret is in that answer
  only), `ListOutgoingWebhooks`, `SetOutgoingWebhookEnabled`,
  `DeleteOutgoingWebhook`, `SendOutgoingWebhookTest`, and the delivery log:
  `ListOutgoingWebhookDeliveries`, `RetryOutgoingWebhookDelivery`,
  `StopOutgoingWebhookDelivery`. The events are constants, `incident.raised`
  among them.
- **Receiving a delivery.** `ReadWebhook` verifies a delivery's v2 signature
  over the raw body, refuses one signed more than five minutes from the
  receiver's clock, and parses it into a `Delivery` carrying its
  `DeliveryID`. `VerifyWebhook` is the check alone. `SignWebhook` computes the
  same signature for a partner posting to an incoming webhook; a test pins it
  to a value the server's own signer produced.
- **`SimulateWebhookDelivery`** tries a body against an incoming webhook and
  says what a real delivery would do, acting on nothing.
- **Batch retry and cancel.** `StartBatchOperation` counts the instances a
  filter matches, or, with `Apply`, starts retrying or cancelling them;
  `GetBatchOperation`, `ListBatchOperations`, `ListBatchOperationItems` and
  `StopBatchOperation` follow it.
- **The audit log**, `ListOperations`: who did what across the organization,
  newest first, filtered and paged.
- **Retention.** `GetRetentionHold`, `PlaceRetentionHold`,
  `ReleaseRetentionHold`, `ListRetentionHolds`; and `SetRetentionPeriod`,
  `ListRetentionPeriods`, `RetentionPeriodHistory` for a process's own period.
- **Decisions.** `EvaluateDecision` runs a DMN table on inputs without
  starting a process, the live version or one named by
  `WithDecisionVersion`, and `DecisionResult` says which lines matched and
  which version decided. Served since Metis v0.3.0.
- **Versions.** `ListLiveVersions`, `ListVersions` (with running counts and
  any cutover arranged), `PromoteVersion`, `ScheduleVersion` and
  `CancelScheduledVersion`. Served since Metis v0.3.0.
- **Where work stands.** `ListInstancesPage` is `ListInstances` with the
  project-wide `StatusCounts` and `NeedsAttention` the server already sent
  and the SDK dropped. `ListSubProcesses` follows call activities to their
  child instances (v0.3.0). `ListWaiting` counts running work per step, and
  `ListDeadlines` lists open tasks with a due date, overdue first, with
  `Deadlines.Overdue` (v0.4.0).
- **User tasks in flow order.** `ListUserTasksInOrder` and `ParseFlow` read
  a diagram into a `Flow` per process whose `Steps` are in the order work
  reaches them — Submit, Checker, Approval — each linked to the steps
  that come `Next()` and `Previous()`, gateways and system steps passed
  over, a send-back told apart by `SendsBackTo`. A step carries its lane,
  the `SubProcess` holding it, its documentation, who it is for
  (`Assignment`: assignee, candidate users and groups, form) and how it
  repeats (`MultiInstance`). Works against every server: it reads the
  exported diagram.
- **`ListClaimableTasks`**: the unclaimed tasks the signed-in user may
  claim, through their own name or their groups. Served since Metis v0.2.0.
- **Waiting for an outcome.** `WaitForInstance(id, WaitOptions{Until, Poll})`
  and `StartAndWait`, with `ErrInstanceFailed` and `*WaitError` carrying the
  instance as last read. `Instance.Tokens` and `Instance.WaitingAt(step)` say
  where an instance stands.
- **`SendMessageTo`** sends a message only once the instance is waiting at the
  step that catches it, and otherwise fails with `ErrNoReceiver` instead of
  having the server drop it.
- **Doing a thing once.** `StartProcessOnce` finds the case's instance by
  business key and process before starting one, and looks again after a lost
  answer. `CompleteTaskSafely` and `ClaimAndComplete` read the task before
  and after, answer nil for a task the user already completed, and report
  somebody else's with a `*TaskConflictError` matching `ErrTaskTakenByOther`
  or `ErrTaskClosed`. `CurrentUser` says who is signed in, from `Login` or
  `GET /api/v1/users/me` (v0.5.0).
- **Guarded releases.** `ReleaseVersion` runs a process's saved simulation
  cases on the new diagram and deploys only if they pass, refusing with
  `ErrReleaseBlocked` otherwise. Its `ReleaseReport` names the version
  released, the one live before, the versions still running instances and,
  with `PlanMigrations`, a dry-run `MigrationPlan` for each. `PlanMigration`
  asks for one plan; it never applies. Planning is an administrator's, from
  v0.3.0.
- **`WebhookHandler`** is a whole receiver for outgoing webhooks. It verifies
  each delivery, answers a repeat of one already handled without handling it
  again (`DeliveryStore`, with `NewMemoryDeliveryStore` for one process), and
  answers so that Metis retries what failed. `WebhookHandlers` routes by event.
- **Operating after an outage.** `RetryFailed` previews, refuses more than
  `MaxInstances` with `ErrTooMany`, and starts one retry batch operation,
  stopping it at once if it took more than allowed. `WaitForBatch` waits for an
  operation to finish. `WatchIncidents` yields each open incident of a project
  once as it appears. `StartMany` starts many instances with bounded
  concurrency, each case once when it has a business key.
- **Whole listings.** `AllInstances`, `AllTasks`, `AllClaimableTasks`,
  `AllDefinitions`, `AllBatchOperationItems`, `AllOperations` and
  `AllOutgoingWebhookDeliveries` walk every page as an `iter.Seq2`, reading a
  page only when the loop reaches it. Rows pushed onto the next page by inserts
  are yielded once; a server that ignores paging ends the walk with
  `ErrPagingStalled`.
- **`WithRetry(RetryPolicy{...})`** sends a GET again after a network failure
  or a 429, 500, 502, 503 or 504, with jittered doubling waits and the
  server's `Retry-After` honoured up to `Max`. Writes are never retried.
  `APIError.RetryAfter` carries the header. Off unless set.
- **Case work.** `UpdateTask` renames a task, sets its priority, and moves or
  removes its due date, with a reason; `ActivateAdHocTask` starts an optional
  step of an ad-hoc sub-process. Served since Metis v0.3.0.

### Changed

- **`examples/approvals` has a line-change scenario.** `run.sh change`
  gives the supervisor step to Tono, as when Budi leaves, and moves the
  requests waiting for Budi to him, keeping the rest on their line.
- **The `…PersonTask` calls are deprecated.** `ListPersonTasks`,
  `GetPersonTask`, `ClaimPersonTask`, `ReleasePersonTask` and
  `CompletePersonTask` still work; use `Inbox`, `GetTask`, `ClaimTask`,
  `UnclaimTask` and `CompleteTask` on a client signed in as the person.
- **`examples/approvals` uses approval lines.** It no longer ships a BPMN file
  or a decision table: the line is a Go value, defined at seed time, and the
  backend is a third shorter.
- **`StartProcess` and `FetchAndLock` take options** (`...StartOption`,
  `...FetchOption`). Every call compiles as before; only code that stores
  either method in a variable of the old function type needs the new one.
- **References are objects, not ID strings (breaking).** Where one object
  names another, the field is now a typed reference that holds the ID and
  loads or acts on what it names: `InstanceRef` (`Get`, `Incidents`,
  `Tasks`), `TaskRef`, `ProjectRef` (`Get`, `Process`), `ProcessRef`
  (`Versions`, `Start`), `StepRef` (`In(flow)`), `IncidentRef` (`Resolve`),
  `WebhookRef`, `DeliveryRef` (`Retry`, `Stop`), `ReleaseRef` (`Cancel`) and
  `DecisionRef` (`Evaluate`). Each takes only its own kind, so an instance ID
  cannot go where a task is meant, and none calls the server until asked.
  On the wire a reference is still the bare ID. Renamed fields:
  `Operation.ProjectID/InstanceID/NodeID/NodeName` → `Project`, `Instance`,
  `Step`; `AuditEntry.NodeID/NodeName` → `Step`; `RetentionHold.ProjectID/
  InstanceID` → `Project`, `Instance`; `RetentionPeriod` and `SimulationCase`
  `ProjectID` + `ProcessKey` → `Process`; `BatchOperation.ProjectID` →
  `Project`; `BatchItem.InstanceID` and `SimulationReplay.InstanceID` →
  `Instance`; `OutgoingWebhook.ProjectID` and `Delivery.ProjectID` →
  `Project`; `DeliveryInstance.ProcessKey` → `Process`; `WebhookTest.DeliveryID`
  → `Delivery`; `WebhookDelivery.WebhookID` → `Webhook`; the anonymous
  `WebhookSimulationResult.Waiting` and `Starts` rows are now
  `WebhookWaiter` and `WebhookStart`. `Instance`, `UserTask` and `Incident`
  gain `Ref()`, and `UserTask` and `Incident` gain `Step()`. `GetProject`
  is new. Filters and arguments still take IDs.
- **`ProjectRef` is no longer an alias of `Project`.** The deprecated alias
  gave its name to the project reference above; use `Project` for a project.

## [0.2.0] — 2026-10-16

Brings the client up to **Metis v0.5.0**. Nothing that compiled against v0.1.x
stops compiling, and everything still works against older servers; what a
v0.5.0 server now asks of a caller is under **Changed**.

### Added

- **A reason on a hand-over.** `AssignTask`, `DelegateTask` and `UnclaimTask`
  take `WithReason("…")`. From Metis v0.5.0 the server refuses a hand-over by
  anybody but the task's holder — an administrator's token, typically — with a
  400 until it carries one, and keeps it in the task's history. An older server
  ignores it.
- **`ResolveTask`** hands a delegated task back to whoever delegated it, and
  **`ListDelegatedTasks`** lists the caller's delegations still with somebody.
- **`ExtendExternalTaskLock`**, and **`WorkerOptions.ExtendLock`** to have a
  worker use it. While a handler runs, the worker asks for another
  `LockDuration` each time half of what is left has passed, so work may outlast
  the lock it was fetched with without the task being handed to a second
  worker. If the server says the lock is no longer this worker's, the handler is
  stopped at once and the task is not failed, since it is somebody else's. Off
  unless set: a handler that hangs would hold its task for as long as the
  process lives. Against an older server the worker reports that once through
  `OnError` and keeps to the lock it fetched.
- **`GetTimelinePage`** reads one window of an audit trail, with `Total`
  saying how many entries there are in all.
- **`AuditEntry.ID`**.

### Changed

- **`GetTimeline` reads every page.** From Metis v0.5.0 one read of an audit
  trail returns the newest 1,000 entries at most, so a longer trail came back
  cut short with no error. `GetTimeline` now reads on until it holds the whole
  trail, dropping the entries that pages written while it reads would repeat.
  Against an older server it is one request, as before.
- **`CompleteTask`'s documentation says what v0.5.0 allows**: only the
  variables the step's form declares. Anything else is refused with a 400.

### Fixed

- **`AuditEntry.NodeID`, `NodeName` and `CreatedAt` are filled in.** The server
  sends the step as a nested `node` and the time as `timestamp`, so all three
  were always empty. Both spellings are read.

## [0.1.2] — 2026-10-16

### Fixed

- **A worker no longer runs a task after its lock has run out.** The tasks of
  one fetch share one lock and run in turn, but each handler was given a fresh
  `LockDuration`, so with the default five tasks the last could run up to five
  minutes on a lock that expired after one, while the engine handed it to
  another worker. A handler now gets what is left of the batch's lock, and a
  task whose lock is already gone is skipped (reported through `OnError`) and
  fetched again later.
- **Stopping a worker no longer loses finished work.** The completion was sent
  on the cancelled context and failed at once, so the work ran again wherever
  the task went next. Report-backs now outlive shutdown by up to ten seconds.
- **Stopping a worker no longer spends a retry.** A handler that returned
  because it was cancelled was reported as a failure, which cost a retry and,
  on the last one, raised an incident for a deploy. Such tasks are now left to
  their lock, and the rest of the batch is not started.
- **`ParseNodes` reads `<adHocSubProcess>`.** That is how the engine exports an
  ad-hoc sub-process, and every step inside one, user tasks included, was
  missing from `ListDefinitionNodes` and `ListUserTaskNodes`.
- **A response over the 8 MiB read cap says so** instead of failing with
  "unexpected end of JSON input".
- **`WithHTTPClient(nil)` keeps the default client** instead of panicking on
  the first request.

## [0.1.1] — 2026-09-21

### Changed

- **The server requirement is now a version rather than a hint.** v0.1.0 said
  the instance filter, the instance and by-assignee paging, and `Node.Type`
  needed a server "newer than v0.2.0" — true but unhelpful, because at the time
  no release contained them and there was nothing to point at. They shipped in
  **Metis v0.3.0**, so the README table, the `ListTasks` documentation and the
  `ErrFilterUnsupported` message all name that version now.

  No behaviour changed. The guard still refuses an unfiltered answer; it just
  tells you which release fixes it.

### Verified

- **Run against a live engine for the first time.** Everything until now was
  checked against an in-process fake, which proves the client is self-consistent
  and not that it agrees with a server. `examples/quickstart` now runs end to
  end against a real Metis: deploy, start, a worker serving the external task,
  a human task claimed and completed, the instance finishing, and a twelve-entry
  timeline read back.

  The rest of the surface was exercised the same way. Three results were worth
  having: `ListUserTaskNodes` parses BPMN the server really exported rather than
  a fixture; `Node.Type` arrives populated, confirming end to end that the
  server carries it; and the `ErrFilterUnsupported` guard stays quiet against a
  server that does filter, which is the failure a guard like that invites.

### Added

- **A release workflow.** v0.1.0 was tagged by hand. A tag now runs the suite at
  the commit being released, refuses a version the changelog does not describe,
  and — the part the working tree cannot tell you — fetches the published
  version into a clean module through the proxy to check it resolves for
  somebody who is not you.

### Internal

- **Numeric accessor coverage, 33% to complete.** `Variables.Float64` is a type
  switch over six shapes a number can arrive in, and only two arms were
  exercised; the others were reached through `Int` and `Int64` instead. Each
  accessor is now tested against every shape, and against the fractions and
  non-numbers each must refuse. Package coverage 93.6% to 95.9%.

## [0.1.0] — 2026-09-13

The first release published from this module path.

The client existed before, inside the server repository at
`github.com/gsoultan/metis/sdk`, but was never tagged there — it versioned with
the engine. Everything under *Fixed* and *Changed* below is relative to that
in-server version; **for a new user this is simply what the package does**, and
the last section lists it in full.

### Requires

Any Metis server for the bulk of the surface. Three things need one newer than
**v0.2.0**, because the endpoints behind them were added or corrected after that
release: filtering tasks by instance, paging on the instance and by-assignee
listings, and `Node.Type` on a task. See the server compatibility table in the
README; the SDK refuses rather than guesses where the difference would otherwise
be silent.

### Fixed

- **`ClaimTask` and `CompleteTask` took a user the server ignores.** Both had a
  `userID` parameter that was sent as `user_id` in the body and then discarded:
  the server reads the acting user from the token (`principal.Username`) and has
  no way to accept an override. Passing somebody else's ID looked like acting on
  their behalf and silently acted as yourself.

  The parameter is gone, because a parameter that does nothing is worse than no
  parameter at all:

  ```go
  client.ClaimTask(ctx, taskID, userID)              →  client.ClaimTask(ctx, taskID)
  client.CompleteTask(ctx, taskID, userID, vars)     →  client.CompleteTask(ctx, taskID, vars)
  ```

  If you were passing the signed-in user's own ID, delete the argument. If you
  were passing somebody else's, you were not doing what you thought — use the
  new `AssignTask`, which genuinely names a person.

### Added

- **Go 1.27 is required**, matching the server so both repositories build on one
  toolchain. The code itself needs only 1.24 — the `omitzero` struct tags, and
  `testing.T.Context` in the tests — so the directive can be lowered to that
  without touching a line of source if importing from an older project ever
  matters more than staying in step.

  `Variables.As[T]()` is a generic method, legal only from 1.27, and is the one
  declaration that pins that floor. Everything else generic here —
  `VariablesOf`, `NewTypedWorker` — is a package-level function that would
  compile on any Go with generics.

- **`Variables.As[T]()`, `VariablesOf`, and `NewTypedWorker`** — types for the
  half of the problem where types are knowable.

  `Variables` stays `map[string]any` because the wire is heterogeneous: one
  instance carries a number, a string, a bool and a nested object at once, so no
  single type parameter describes it. What *is* knowable is the shape your own
  code expects, and there a type parameter is honest — the conversion becomes a
  decoder's job rather than a guess:

  ```go
  refund, err := task.Variables.As[Refund]()   // generic form of Decode
  vars, err := metis.VariablesOf(result)       // and back
  ```

  `NewTypedWorker` applies that to a whole worker: the handler receives a
  `*TypedTask[In]` with the variables already decoded and returns a value that
  becomes the variables written back, so an `int` declared as an `int` arrives
  as one. Both type parameters are inferred from the handler. It returns a plain
  `*Worker`, so typed and untyped workers mix. A task whose variables do not fit
  fails *that task* — the same path as a handler error — because a shape
  mismatch means the diagram and the worker have drifted apart, and retrying
  will not fix it.

  Deliberately absent: a generic `Get[T](key)` accessor. Values arrive as `any`
  and every JSON number is a `float64`, so `v[key].(T)` fails for the commonest
  case, and making it work means a hard-coded list of types behind a signature
  that claims to accept all of them — `Get[int]` succeeding while `Get[uint]`
  silently returns false. The named accessors say what they handle.

- **Typed accessors on `Variables`**, because JSON has one number type and every
  number the engine sends is therefore a `float64`. `vars["amount"].(int)`
  panics on values the server sends routinely; `vars.Int("amount")` reads 900
  out of a `900.0` and reports failure instead of panicking on an absent key or
  a surprising type. `String`, `Bool`, `Int`, `Int64`, `Float64`, `Time`, `Map`,
  `Slice`, each with an `…Or` fallback form, plus `Has`, `Decode` into a struct,
  and a non-mutating `Merge`. `Int` refuses a fractional number rather than
  truncating it. A nil `Variables` is safe to read from.

  `Variables` changed from a type alias to a defined type to carry them. Go's
  assignability rules mean a plain `map[string]any` still passes wherever
  `Variables` is expected, so this is a source-compatible change for
  essentially all code.

- **Typed statuses.** `ProcessStatus` and `TaskStatus` replace bare strings, with
  the full set of constants the server actually produces — the previous doc
  comment listed four of the six task statuses and trailed off in an ellipsis.
  `TaskStatus.IsOpen` is the predicate an inbox filters on; `ProcessStatus.IsFinished`
  is deliberately false for `suspended`, which is stopped but waiting for an
  operator rather than done.

- **`ListDefinitions`**, for finding a definition ID you did not deploy
  yourself. The SDK could only produce one from `ImportDefinition`, which made
  `ExportDefinition` and `ListUserTaskNodes` reachable only for a process
  deployed in the same program. A project keeps every version of every process,
  so the listing is paged, and `Definition` gained `CreatedAt` (what it is
  ordered by) and `Nodes` — the latter always empty in a listing, because the
  server selects scalar columns there and never loads the graph.

- **`ListIncidents` and `ResolveIncident`.** The SDK could report an instance at
  `ProcessFailed` and not say why. An incident names the step that failed and
  what it said; resolved ones are returned too, so an instance that recovered
  keeps its history, and `Incident.IsOpen` filters to what still blocks.
  Resolving is an operator action, not a retry.

- **`GetExecutionPath`**, the route a run took: the steps it reached in
  first-visit order, with a count per step. `Visits`, `Reached` and `Looped`
  read the counts, which are what make a loop visible — a node entered four
  times is one entry with a four. Built from the audit trail, so the nodes carry
  element IDs without labels.

- **`ListTasksByAssignee`**, the listing behind one person's inbox, with a
  paging-only `PageOptions` because that endpoint takes no other filter.

- **`DelegateTask`**, completing the hand-over pair. Assigning says the task is
  now theirs; delegating says they are acting on it for you. Both are guarded
  server-side for an administrator or the current holder.

- **`ListTasksOptions.InstanceID`**, to ask what one run is waiting on. The
  task endpoint previously read only a project, so this had to be answered by
  listing a project and matching client-side — which worked only while the task
  was still on a reachable page. It is now a server-side filter, so the total
  and the paging describe the instance's tasks rather than the project's.
  `LatestTask` takes the same options and answers for either scope.

- **Paging on `ListInstances`**, via the new `ListInstancesOptions`. The
  endpoint declared `page` and `page_size` and the query honoured them, but the
  HTTP decoder never read them off the query string, so every caller got the
  first page and no way past it. Both `LatestInstance` and `LatestTask` now ask
  the server for a single row rather than a page they would discard.

- **`ListInstances` and `LatestInstance`**, for finding a run you did not start
  yourself. The SDK could previously only fetch an instance by an ID you already
  held, so a process started elsewhere was unreachable. Instances come back
  newest first — the server orders by creation time descending — and
  `LatestInstance` returns `ErrNoInstances` for an empty project rather than a
  nil that callers have to remember to check.

- **`ListUserTaskNodes` and `ListDefinitionNodes`**, answering what a process
  *has* rather than what a run of it has reached — the design-time question the
  SDK previously could not answer at all. `ListUserTaskNodes` returns a
  definition's `userTask` elements in diagram order; `ListDefinitionNodes`
  returns every node, typed.

  The engine has no endpoint for this: the definition listing selects scalar
  columns only and never populates `nodes`, and there is no single-definition
  route. So both export the BPMN and parse it client-side with `encoding/xml` —
  no new dependency, but one round trip and the size of the diagram, which is
  worth caching. `ParseNodes` is exported for callers who already hold the XML,
  and `NodesOfType` filters a result.

  The parser matches elements by local name, so any namespace prefix works; it
  descends into sub-processes and covers every `<process>` in a collaboration;
  and it types end events by their children, distinguishing
  `NodeErrorEndEvent` and `NodeTerminateEndEvent`. Entity attacks fail because
  `encoding/xml` is strict, and sub-process nesting is bounded at 100 levels
  because the walk recurses and a Go stack overflow cannot be recovered. Both
  properties are pinned by tests rather than assumed.

- **`NodeType.IsHumanStep`**, true for `NodeUserTask` and `NodeManualTask` —
  the two elements that wait for a person.

- **`UserTask.Type` and `UserTask.CreatedAt`**, two fields the server has always
  sent and the SDK silently dropped. `Type` is the BPMN element kind, and it is
  the field to read: current servers also fill in `Node.Type`, but older ones do
  not, while `UserTask.Type` works against both. `CreatedAt` is what listings
  are ordered by, so without it "latest" was not answerable from a response.
  `Node.Name` stays empty by design — a task can be renamed, which detaches its
  name from the diagram's label.

- **`NodeType` with the engine's full element vocabulary** — `NodeUserTask`,
  `NodeServiceTask`, `NodeScriptTask`, `NodeManualTask`, the gateways, the
  events. `Node.Type` is typed with it too, though that one is empty in
  practice; the doc now says so rather than implying a value that never comes.

- **`UserTask.NodeID` and `ExternalTask.NodeID`**, for the BPMN element a task
  came from, without a nil check at every call site.

- **`LatestTask`**, the most recently created human task in a project, with
  `ErrNoTasks` for an empty one. It mirrors `LatestInstance`, and returns the
  newest task whatever its status — `TaskStatus.IsOpen` is the filter for the
  newest task still needing somebody.

- **`UnclaimTask`** to give a task back to the inbox, and **`AssignTask`** to
  hand one to a named person. The inbox cycle was previously claim-and-complete
  with no way to release, and no way to act for somebody else at all.

- **`IsInvalid`** (400 — your request was wrong, retrying will not help) and
  **`IsServerError`** (5xx — worth retrying) alongside the existing `IsNotFound`
  and `IsUnauthorized`. Notably absent: a conflict predicate, because the server
  never answers 409.

- **Convenience accessors for the nil relations** sparse responses leave behind:
  `UserTask.AssigneeUsername`, `UserTask.InstanceID`, `ExternalTask.InstanceID`,
  `Instance.IsFinished`, `UserTask.IsOpen`, and `AuditEntry.Text` for the line
  to show a person.

- **`doc.go`**, explaining the domain model — project, definition, instance,
  node, task — and the difference between the two kinds of task, which is the
  thing the package's own naming did least to make obvious.

### Changed

- **`Task` is now `UserTask`.** The package has two kinds of task and the bare
  name did not say which; `UserTask` and `ExternalTask` read as the siblings
  they are. Several other types lost their `Ref` suffix, which described how the
  server serializes them rather than what they are:

  ```go
  Task            →  UserTask
  ProcessInstance →  Instance
  DefinitionRef   →  Definition
  NodeRef         →  Node
  UserRef         →  User
  ProjectRef      →  Project
  ```

  **Every old name still works** — each is a type alias, marked deprecated. No
  code breaks on this rename; the aliases go in a future release.

- **The SDK is its own repository.** It was already its own Go module inside the
  server repository; it is now published from `github.com/gsoultan/metis-sdk`.
  The package name and every exported symbol are unchanged, so the move is one
  line in `go.mod` and one in each import:

  ```go
  github.com/gsoultan/metis/sdk  →  github.com/gsoultan/metis-sdk
  ```

  Splitting it out makes the zero-dependency promise enforceable on its own
  terms — CI here fails the build if `go.mod` grows a `require` block — and lets
  the client version independently of the engine it talks to.

### The client in full

Listed for anyone arriving without the history above. This is the surface as it
shipped inside the server, and it is still here.

- **A client with nothing in it but the client.** `Client` talks to one server
  as one authenticated principal, is safe for concurrent use, and depends on
  nothing outside the standard library. Every request is bounded by a 30s
  default timeout; error bodies are read under an 8 MiB limit so a proxy's HTML
  error page cannot become an unbounded allocation.
- **Authentication.** `Login` with a username and password, or `WithToken` when
  the token comes from a secret store. `SetOrganization` picks which of a
  caller's organizations later requests act in.
- **Definitions and instances.** `ListProjects`, `ImportDefinition`,
  `ExportDefinition`, `StartProcess`, `GetInstance`, and `GetTimeline` for the
  plain-language audit trail.
- **Messages and signals.** `SendMessage` correlates into the one instance
  waiting; `BroadcastSignal` reaches every instance in the project.
- **Human tasks.** `ListTasks` with paging, `GetTask`, `ClaimTask`,
  `CompleteTask`.
- **External-task workers.** `Worker` long-polls a topic and runs a `Handler`
  per task. It survives transient failures rather than exiting on them,
  surfacing them through `OnError`; it contains a panicking handler so one
  poison task cannot stop the topic; and it cancels the handler's context when
  the lock would expire, because working past a lock another worker may hold is
  how two workers charge the same card twice. `FetchAndLock`,
  `CompleteExternalTask` and `FailExternalTask` are exported for callers who
  want to run the loop themselves.
- **Errors worth branching on.** `*APIError` carries the status and the server's
  message; `IsNotFound` and `IsUnauthorized` cover what callers actually check.
- **Lean response types** that ignore unknown fields, so a newer server keeps
  working with an older SDK.
- **`examples/quickstart`**, which runs the whole journey against a live server
  rather than a mock.
