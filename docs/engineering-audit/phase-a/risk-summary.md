# A05 risk register: Phase A baseline

Pinned commit: `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`. The accompanying `risk-register.jsonl` contains **85 distinct risks, hypotheses or verification gates**. Proposed accountable domains are suggestions, not assignments; no tracked CODEOWNERS was present at the pinned commit. Severity is separate from master package priority and is not a change to the work order. A P0 evidence gap explicitly blocks a critical assurance claim; it is not a discovered loss or disclosure.

| Evidence class | Count | Meaning |
| --- | ---: | --- |
| confirmed-isolated | 9 | An identified controlled fixture directly produced the scoped outcome, including an isolated browser failure still unattributed. Adjacent behaviors may remain static only as stated per row. |
| source-confirmed | 55 | Source supports the behavior or contract mismatch; production occurrence/impact and scenarios not tested remain unverified. |
| hypothesis | 7 | Source suggests a possible result or measurement risk but attribution or outcome is unproven. |
| external-evidence-gap | 14 | Needed independent runtime, identity, release, policy or operational evidence is not established by this audit. Narrow local evidence may still exist. |

Severity distribution: **P0 2, P1 48, P2 34, P3 1**. No confirmed production incident, successful exploitation, real transfer, policy approval or release eligibility follows from this file.

The register consolidates the core data, API/admin, commerce, web and ops maps, their supplemental ledgers, the lead synthesis and root's booking/reviews notes. Incoming labels are retained as aliases. Closely related findings with independent failures or acceptance boundaries remain separate and linked (for example: scoped command replay, calendar action identity, separate lock-order cases, media vs ingress timeouts, current offline mismatch vs historical docs, DNS vs retained receipt and actual vendor approval).

Verification of the register only: unique IDs and aliases, valid master task IDs and task priorities, existing related records, all pinned source reference blobs and line bounds, all linked audit artifacts exist, and JSONL round trips. No additional tests, endpoints, external checks or product edits were performed.

Later local evidence: the lapsed request-receipt and apex custom-mode redirect findings were reproduced in a synthetic Go fixture, independently of this register snapshot (see baseline-checks.json).
