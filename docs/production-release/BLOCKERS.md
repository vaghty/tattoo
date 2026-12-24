# Blockers

- Hosted CI fails (including isolated candidate run); dev/FE jobs had zero steps and representative logs unavailable. Need trusted healthy runner and actual exact-candidate result, not bypass/missing checks. Ops draft self-hosted runner remains unverified.
- Independent real-device iOS/Android, assistive technology (VoiceOver/TalkBack), moderated Persian tasks unavailable. Browser emulation is not substitute.
- Production-like isolated topology, artifact registry/custodian trust and old/known-good image digests unavailable. Need actual staging access and signed admission packet, paired backup + restore, capacity and 24h soak/fault proof. No deployment access requested or assumed.
- External auto-deploy configuration cannot be established from repo YAML. Do not promote main or tags until verified safe.
- Full security/finance/tenant/DB/realtime integration and rubric evidence remain in progress. No domain/whole item scores asserted >=9 without matching proof.
