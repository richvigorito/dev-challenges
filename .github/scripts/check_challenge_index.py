import argparse
import posixpath
import re
import sys
from pathlib import Path
from urllib.parse import unquote, urlsplit


MARKDOWN_LINK = re.compile(r'(?<!!)\[[^\]\n]*\]\(\s*<?([^\s)>]+)>?(?:\s+["\'][^\n]*?["\'])?\s*\)')


def check_index(root: Path):
    challenges_dir = root / "challenges"
    if not challenges_dir.is_dir():
        return [f"Challenge directory not found: {challenges_dir}"], 0

    challenges = sorted(path for path in challenges_dir.glob("week*") if path.is_dir())
    if not challenges:
        return [f"No week* directories found in {challenges_dir}"], 0

    try:
        index = (root / "README.md").read_text(encoding="utf-8")
    except OSError as error:
        return [f"Cannot read root README.md: {error}"], len(challenges)

    links = set()
    for destination in MARKDOWN_LINK.findall(index):
        url = urlsplit(destination)
        if not url.scheme and not url.netloc:
            links.add(posixpath.normpath(unquote(url.path)))

    errors = []
    for challenge in challenges:
        if not (challenge / "README.md").is_file():
            errors.append(f"Missing README: challenges/{challenge.name}/README.md")

        path = f"challenges/{challenge.name}"
        if path not in links and f"{path}/README.md" not in links:
            errors.append(f"Missing root README link: {path}")

    return errors, len(challenges)


def main():
    parser = argparse.ArgumentParser(description="Check the root challenge index.")
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[2])
    args = parser.parse_args()

    errors, count = check_index(args.root)
    if errors:
        for error in errors:
            print(error, file=sys.stderr)
        return 1

    print(f"Challenge index OK: {count} challenges have READMEs and index links.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
