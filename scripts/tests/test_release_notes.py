import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "scripts" / "release-notes.sh"


class ReleaseNotesTests(unittest.TestCase):
    def test_candidate_notes_cover_changes_since_previous_tag(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            script = root / "scripts" / SCRIPT.name
            script.parent.mkdir()
            shutil.copyfile(SCRIPT, script)
            output = root / "release-notes.md"
            git = ["git", "-C", directory, "-c", "user.name=Test",
                   "-c", "user.email=test@example.invalid"]
            subprocess.run([*git, "init", "-q"], check=True)
            subprocess.run([*git, "commit", "--allow-empty", "-qm", "Previous change"], check=True)
            subprocess.run([*git, "tag", "v1.0.0"], check=True)
            subprocess.run([*git, "commit", "--allow-empty", "-qm", "New change"], check=True)
            subprocess.run([*git, "tag", "v1.1.0"], check=True)
            result = subprocess.run(
                ["bash", str(script), "1.1.0", str(output)],
                capture_output=True, text=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            notes = output.read_text()
            self.assertIn("New change", notes)
            self.assertNotIn("Previous change", notes)

    def test_invalid_version_fails_without_output(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "release-notes.md"
            result = subprocess.run(
                ["bash", str(SCRIPT), "v1.2.3", str(output)],
                capture_output=True, text=True,
            )
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("VERSION must be numeric and dotted", result.stderr)
            self.assertFalse(output.exists())

    def test_missing_history_fails_without_output(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            scripts = root / "scripts"
            scripts.mkdir()
            copied_script = scripts / "release-notes.sh"
            shutil.copyfile(SCRIPT, copied_script)
            output = root / "release-notes.md"
            result = subprocess.run(
                ["bash", str(copied_script), "1.2.3", str(output)],
                capture_output=True, text=True,
            )
            self.assertNotEqual(result.returncode, 0)
            self.assertFalse(output.exists())


if __name__ == "__main__":
    unittest.main()
