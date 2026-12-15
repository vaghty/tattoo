from dataclasses import replace
import hashlib
from pathlib import Path
import subprocess
import tempfile
import unittest

from admission import NAMESPACE, TrustedPolicy, admit
from test_release_manifest import fixture, serialize


class AdmissionTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.keys = [self.root / n for n in ("trusted", "untrusted")]
        for key in self.keys:
            subprocess.run(["/usr/bin/ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", str(key)],
                           check=True, capture_output=True)
        text = self.keys[0].with_suffix(".pub").read_text()
        self.policy = TrustedPolicy(" ".join(text.split()[:2]), "ghcr.io/vaghty/tattoo-app",
                                    "ghcr.io/vaghty/tattoo-admin", "linux/amd64", 1, 2)
        value, base = fixture()
        self.manifest = serialize(value)
        self.approval = {"version": 1, "repository": "vaghty/tattoo", "environment": "production",
                         "operation": "deploy", "sequence": 123, "issued": 5000, "expires": 5100,
                         "manifest_digest": "sha256:" + hashlib.sha256(self.manifest).hexdigest(),
                         "commit": base.commit, "tree": base.tree,
                         "workflow_run_id": 100, "workflow_run_attempt": 1}

    def signed(self, data=None, key=0, namespace=NAMESPACE):
        p = self.root / "approval"
        p.write_bytes(serialize(self.approval if data is None else data))
        sig = p.with_suffix(".sig")
        sig.unlink(missing_ok=True)
        subprocess.run(["/usr/bin/ssh-keygen", "-Y", "sign", "-f", str(self.keys[key]),
                        "-n", namespace, str(p)], check=True, capture_output=True)
        return p.read_bytes(), sig.read_bytes()

    def test_signed_exact_identity(self):
        raw, sig = self.signed()
        seq, manifest = admit(self.manifest, raw, sig, self.policy, last_sequence=122, now=5000)
        self.assertEqual(seq, 123)
        self.assertEqual(manifest["commit"], self.approval["commit"])

    def test_replay_expiration_and_wrong_clock(self):
        raw, sig = self.signed()
        for seq, clock in [(123, 5000), (124, 5000), (122, 5100), (122, 4999)]:
            with self.subTest(seq=seq, clock=clock), self.assertRaises(ValueError):
                admit(self.manifest, raw, sig, self.policy, last_sequence=seq, now=clock)

    def test_untrusted_signature_namespace_or_modified_bytes(self):
        raw, sig = self.signed()
        cases = [self.signed(key=1), self.signed(namespace="other-repo"), (raw + b"\n", sig)]
        for a, s in cases:
            with self.assertRaises(ValueError):
                admit(self.manifest, a, s, self.policy, last_sequence=122, now=5050)

    def test_signed_wrong_target_or_mismatched_manifest(self):
        a, s = self.signed(dict(self.approval, repository="other/repo"))
        with self.assertRaisesRegex(ValueError, "target mismatch"):
            admit(self.manifest, a, s, self.policy, last_sequence=122, now=5050)
        a, s = self.signed()
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            admit(self.manifest + b"\n", a, s, self.policy, last_sequence=122, now=5050)

    def test_no_algorithm_or_signer_directives_in_key_policy(self):
        a, s = self.signed()
        policy = replace(self.policy, signing_public_key=self.policy.signing_public_key + "\nextra")
        with self.assertRaises(ValueError):
            admit(self.manifest, a, s, policy, last_sequence=122, now=5050)
