import os
import subprocess
import unittest
from unittest.mock import patch

from host_inventory import docker_facts, filesystem, kvm


class InventoryTests(unittest.TestCase):
    def test_only_allowlisted_docker_fields_and_local_socket(self):
        with patch("host_inventory.shutil.which", return_value="/usr/bin/docker"):
            with patch("host_inventory.subprocess.run") as run:
                run.return_value.stdout = "api|sha256:example|Up 10 minutes|vaghty-barbers\n"
                self.assertEqual(docker_facts()["containers"][0]["compose_project"], "vaghty-barbers")
                self.assertIn("unix:///var/run/docker.sock", run.call_args.args[0])
                self.assertNotIn("DOCKER_CONTEXT", run.call_args.kwargs["env"])
                self.assertNotIn("inspect", run.call_args.args[0])

    def test_docker_failure_does_not_return_stderr(self):
        with patch("host_inventory.shutil.which", return_value="/usr/bin/docker"):
            with patch("host_inventory.subprocess.run", side_effect=subprocess.CalledProcessError(
                    1, "docker", stderr="do-not-return")):
                self.assertEqual(docker_facts(),
                                 {"available": True, "local_inventory_readable": False})

    def test_device_missing_and_disk_inodes(self):
        with patch("host_inventory.os.stat", side_effect=FileNotFoundError):
            self.assertFalse(kvm()["character_device"])
        data = filesystem(os.getcwd())
        self.assertIn("available_inodes", data)
        self.assertGreater(data["capacity_bytes"], 0)
