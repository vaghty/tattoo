# Vaghty Android program

- [Pinned implementation plan](VAGHTY_ANDROID_AGENT_IMPLEMENTATION_PLAN.md)
- [A01 repository baseline and decision record](baseline.md)
- [Machine-readable task graph](state.json) and [work cards](tasks/)
- [Evidence and limitations](evidence/)
- [Native toolchain candidate preflight](decisions/A03-native-toolchain-candidates.md)

This branch is for review of the Android baseline, not a released or
release-ready app. `main` is the proposed reviewed PR target; changes are
not merged or deployed. Follow accepted evidence, not just DAG order.

Validate changes with `python3 docs/mobile/verify-ledger.py` and
`PYTHONDONTWRITEBYTECODE=1 python3 docs/mobile/test-ledger.py`.
Do not rerun `build-ledger.py` over active work: it regenerates the initial
ledger and cards from the plan, discarding execution/reviewer state.
