#!/usr/bin/env python3
"""Read-only native runner preflight. Does not install tools, start adb, or use the network."""
import argparse
import json
import os
from pathlib import Path
import shutil
import sys

def executable(name, candidates=()):
    return bool(shutil.which(name) or any(p.is_file() and os.access(p, os.X_OK) for p in candidates))

def inspect(min_gib, platform):
    roots = [Path(p) for key in ("ANDROID_HOME", "ANDROID_SDK_ROOT")
             if (p := os.environ.get(key))]
    java = os.environ.get("JAVA_HOME")
    bin_dir = [Path(java) / "bin"] if java else []
    sdk_present = any(p.is_dir() for p in roots)
    cmdline = [p for root in roots for p in root.glob("cmdline-tools/*/bin/sdkmanager")]
    checks = {
        "java": executable("java", [p / "java" for p in bin_dir]),
        "javac": executable("javac", [p / "javac" for p in bin_dir]),
        "sdk_directory": sdk_present,
        "sdkmanager": executable("sdkmanager", cmdline),
        "adb_executable": executable("adb", [p / "platform-tools/adb" for p in roots]),
        "disk_headroom": shutil.disk_usage(Path.cwd()).free >= min_gib * 1024**3,
    }
    if platform:
        checks["requested_platform"] = any((p / "platforms" / platform / "android.jar").is_file() for p in roots)
    return {
        "checks": checks,
        "requested_platform": platform,
        "minimum_disk_gib_for_probe": min_gib,
        "unverified": ["SDK/package versions and checksums", "Gradle wrapper integrity",
                       "compile or native library compatibility", "device or Iranian operator reachability",
                       "signing or release"],
        "result": "prerequisites_found" if all(checks.values()) else "prerequisites_missing",
    }

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--min-gib", type=int, default=8, help="Space for the initial probe; not an installation guarantee")
    parser.add_argument("--platform", help="Optional explicitly approved SDK package, e.g. android-36")
    args = parser.parse_args()
    if args.min_gib <= 0 or (args.platform and
                           (not args.platform.startswith("android-") or not args.platform[8:].isdigit())):
        parser.error("Use positive headroom and an Android SDK package in android-N form.")
    result = inspect(args.min_gib, args.platform)
    print(json.dumps(result, indent=2))
    return 0 if result["result"] == "prerequisites_found" else 2

if __name__ == "__main__":
    sys.exit(main())
