import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).with_name("check_challenge_index.py")


class ChallengeIndexTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.challenge = self.root / "challenges" / "week1_example"
        self.challenge.mkdir(parents=True)
        (self.challenge / "README.md").write_text("# Challenge\n", encoding="utf-8")

    def run_checker(self, index):
        (self.root / "README.md").write_text(index, encoding="utf-8")
        return subprocess.run(
            [sys.executable, str(SCRIPT), "--root", str(self.root)],
            capture_output=True,
            text=True,
            check=False,
        )

    def test_valid_link_in_latest_section(self):
        result = self.run_checker("## Latest\n[Week 1](./challenges/week1_example/)\n")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("1 challenges", result.stdout)

    def test_link_to_challenge_readme(self):
        result = self.run_checker("[Week 1](challenges/week1_example/README.md#overview)\n")
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_missing_challenge_readme(self):
        (self.challenge / "README.md").unlink()
        result = self.run_checker("[Week 1](challenges/week1_example)\n")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Missing README: challenges/week1_example/README.md", result.stderr)

    def test_missing_index_link(self):
        result = self.run_checker("The challenge is at challenges/week1_example.\n")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Missing root README link: challenges/week1_example", result.stderr)

    def test_link_to_similar_directory_does_not_match(self):
        result = self.run_checker("[Week 10](challenges/week1_example_extra)\n")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Missing root README link: challenges/week1_example", result.stderr)

    def test_missing_challenges_directory(self):
        result = subprocess.run(
            [sys.executable, str(SCRIPT), "--root", str(self.root / "missing")],
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Challenge directory not found", result.stderr)


if __name__ == "__main__":
    unittest.main()
