"""Offline release approval signatures. No key generation or deployment on the host.

The caller supplies a trusted local policy, last consumed sequence and clock.
The final executor must consume the sequence durably under its host lock before
entry and must separately verify GitHub status and OCI/provenance contents.
"""
from dataclasses import dataclass
import json
from pathlib import Path
import re
import subprocess
import tempfile

from release_manifest import Approval, DIGEST, HEX40, fields, integer, pattern, require
from release_manifest import reject_constant, unique_pairs, verify

NAMESPACE = "vaghty-tattoo-release-v1"
PRINCIPAL = "tattoo-release"
MAX_TTL = 3600


@dataclass(frozen=True)
class TrustedPolicy:
    signing_public_key: str
    app_repository: str
    admin_repository: str
    platform: str
    controller_version: int
    config_version: int


def admit(manifest: bytes, raw: bytes, signature: bytes,
          policy: TrustedPolicy, *, last_sequence: int, now: int):
    require(type(raw) is bytes and 0 < len(raw) <= 8192, "approval size")
    require(type(signature) is bytes and 0 < len(signature) <= 8192, "signature size")
    require(type(last_sequence) is int and last_sequence >= 0, "trusted last sequence")
    integer(now, "trusted current time")
    pattern(policy.signing_public_key, r"ssh-ed25519 [A-Za-z0-9+/]+={0,2}", "pinned Ed25519 public key")
    require(len(policy.signing_public_key) <= 160, "public key size")
    with tempfile.TemporaryDirectory(prefix="tattoo-approval-") as directory:
        path = Path(directory)
        (path / "signers").write_text(f"{PRINCIPAL} {policy.signing_public_key}\n", encoding="ascii")
        (path / "approval.sig").write_bytes(signature)
        try:
            p = subprocess.run(
                ["/usr/bin/ssh-keygen", "-Y", "verify", "-f", str(path / "signers"),
                 "-I", PRINCIPAL, "-n", NAMESPACE, "-s", str(path / "approval.sig")],
                input=raw, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                timeout=5, check=False,
            )
        except (OSError, subprocess.SubprocessError) as exc:
            raise ValueError("Approval signature verifier unavailable") from exc
    require(p.returncode == 0, "approval signature not trusted")
    try:
        approval = json.loads(raw, object_pairs_hook=unique_pairs, parse_constant=reject_constant)
    except (ValueError, RecursionError) as exc:
        raise ValueError("Invalid signed approval JSON") from exc
    fields(approval, "version repository environment operation sequence issued expires "
                     "manifest_digest commit tree workflow_run_id workflow_run_attempt", "approval fields")
    require(type(approval["version"]) is int and approval["version"] == 1, "approval version")
    require((approval["repository"], approval["environment"], approval["operation"])
            == ("vaghty/tattoo", "production", "deploy"), "approval target mismatch")
    for key in ("sequence", "issued", "expires", "workflow_run_id", "workflow_run_attempt"):
        integer(approval[key], "approval " + key)
    require(approval["sequence"] > last_sequence, "stale or replayed approval")
    require(approval["issued"] <= now < approval["expires"]
            and approval["expires"] - approval["issued"] <= MAX_TTL, "approval time bounds")
    pattern(approval["manifest_digest"], DIGEST, "approval digest")
    pattern(approval["commit"], HEX40, "approval commit")
    pattern(approval["tree"], HEX40, "approval tree")
    bound = Approval(approval["manifest_digest"], approval["commit"], approval["tree"],
                     approval["workflow_run_id"], approval["workflow_run_attempt"],
                     policy.app_repository, policy.admin_repository, policy.platform,
                     policy.controller_version, policy.config_version)
    return approval["sequence"], verify(manifest, bound)
