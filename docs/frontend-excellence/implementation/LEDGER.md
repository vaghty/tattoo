# Implementation ledger
|Task|Commit|Implementation and regression evidence|
|---|---|---|
|P00-001|c2b6387|Pinned audit and export baseline. Clean install and cross-engine runs outstanding.|
|P01-001|370281d|provider/setup uses a local step change. profile-submit.spec checks six dirty transitions and three explicit submits.|
|P01-004|3088730|ui/button and ui/dialog constrain slot states and restore lost focus. provider-controls-redesign tests busy and dismissal.|
|P05-001|f1df904|public/discover associates rows and cursor with submitted query. premium.spec covers failure and retry. Deep pagination restoration incomplete.|
|P01-002|6c87022|lib/setup/draft checks schema, scope, revision and expiry. profile-draft unit and profile-submit browser coverage. Discard and cross-tab conflict UX still need review.|
|P01-003 and P03-002|2df7288|provider/studio reads back ambiguous publication and preserves the immutable request. studio-form covers committed, uncertain, conflicting and invalid outcomes. Pending request identity is in memory only.|
|P04-001|d1e14da|Provider shell, workspace menu, home and Studio share the existing request list. Today no longer opens setup. Three studio-form viewport checks pass. Legacy profile and services aliases still lead to Studio.|
|P10-001|9293bbe|Shared metadata, landing, FAQ, static walkthrough, discovery and booking labels. Updated marketing and refinement assertions. Full copy inventory and legacy plan comparisons pending.|
