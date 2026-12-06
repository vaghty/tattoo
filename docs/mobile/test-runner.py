import importlib.util
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('runner', Path(__file__).with_name('verify-runner.py'))
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)

class RunnerPreflightTests(unittest.TestCase):
    def test_missing_tools_is_distinct_from_unverified_build(self):
        with patch.dict(os.environ, {"PATH": ""}, clear=True):
            result = runner.inspect(0, "android-36")
        self.assertEqual(result["result"], "prerequisites_missing")
        self.assertFalse(result["checks"]["requested_platform"])
        self.assertIn("signing or release", result["unverified"])

    def test_present_fake_tools_are_detected_but_not_executed(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for relative in ("java/bin/java", "java/bin/javac", "sdk/cmdline-tools/fixture/bin/sdkmanager", "sdk/platform-tools/adb"):
                file = root / relative
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_text("not a real program")
                file.chmod(0o700)
            jar = root / "sdk/platforms/android-36/android.jar"
            jar.parent.mkdir(parents=True)
            jar.touch()
            with patch.dict(os.environ, {"PATH": "", "ANDROID_HOME": str(root / "sdk"), "JAVA_HOME": str(root / "java")}, clear=True):
                result = runner.inspect(0, "android-36")
        self.assertEqual(result["result"], "prerequisites_found")
        self.assertTrue(all(result["checks"].values()))
        self.assertIn("compile or native library compatibility", result["unverified"])

if __name__ == "__main__":
    unittest.main()
