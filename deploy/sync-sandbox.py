"""Run from a fresh full clone as the sandbox user. Only copy tracked source files."""
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

src = Path(__file__).resolve().parents[1]
dst = Path.home() / "workspace/projects/NSX-Tianshi"
if os.geteuid() == 0 or not dst.is_dir() or dst.resolve() == src or dst.is_symlink():
    raise SystemExit("Use a separate clone and the unprivileged sandbox account.")

def git(*args):
    return subprocess.check_output(["git", "-C", str(src), *args], text=True).strip()

todo = []
for name in git("ls-files").splitlines():
    source, target = src / name, dst / name
    if source.is_symlink() or target.resolve() != target or target.is_symlink():
        raise SystemExit("Check path " + name)
    data = source.read_bytes()
    if git("hash-object", "--no-filters", str(source)) != git("rev-parse", "HEAD:" + name):
        raise SystemExit("Modified source " + name)
    old = target.read_bytes() if target.exists() else None
    if old == data:
        continue
    if old is not None:
        known = git("log", "--format=%H", "HEAD", "--", name).splitlines()
        blob = git("hash-object", "--no-filters", str(target))
        if not any(git("ls-tree", rev, "--", name).split(chr(9))[0].endswith(" " + blob) for rev in known):
            raise SystemExit("Local edits preserved. Review " + name)
    todo.append((name, old))
backup = Path(tempfile.mkdtemp(prefix="tianshi-backup-", dir=dst.parent))
print("Backup", backup, flush=True)
for name, old in todo:
    target = dst / name
    target.parent.mkdir(parents=True, exist_ok=True)
    if old is not None:
        if target.read_bytes() != old:
            raise SystemExit("Concurrent change " + name)
        (backup / name).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(target, backup / name)
        target.write_bytes((src / name).read_bytes())
    else:
        with target.open("xb") as f:
            f.write((src / name).read_bytes())
    if target.read_bytes() != (src / name).read_bytes():
        raise SystemExit("Copy failed " + name)
print("Synced", git("rev-parse", "HEAD"), len(todo), "files. Git metadata and extra files unchanged.")
