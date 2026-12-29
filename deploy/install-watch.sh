#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
[[ $EUID == 0 && $# == 3 ]] || { echo 'Run as root with feed URL, group and canary name.' >&2; exit 1; }
umask 077
cfg=/etc/tianshi-watch
[[ ! -e $cfg ]] || { echo "Existing $cfg found. Review before updating." >&2; exit 1; }
/usr/bin/python3 -I -c 'import sys; assert sys.version_info >= (3,11)'
timeout 20 /usr/bin/python3 -I check_status.py "$@"
echo 'Feed and canary verified.'
install -d -m 0755 /opt/tianshi-watch
install -m 0644 check_status.py watch_status.py /opt/tianshi-watch/
install -m 0644 tianshi-watch@.service tianshi-watch@.timer /etc/systemd/system/
systemd-analyze verify /etc/systemd/system/tianshi-watch@.service /etc/systemd/system/tianshi-watch@.timer
/usr/bin/python3 -I - "$@" <<'PY'
import getpass, pathlib, re, sys
values = sys.argv[1:]
if any(any(c in value for c in "'\r\n") for value in values):
    sys.exit("Unsupported quote or newline in setting")
with open("/dev/tty","w") as tty:
    hook = getpass.getpass("Dedicated Discord test webhook URL: ",stream=tty).strip()
if not re.fullmatch(r"https://discord\.com/api/webhooks/[0-9]+/[A-Za-z0-9._-]+",hook):
    sys.exit("Invalid webhook format")
cfg = pathlib.Path("/etc/tianshi-watch")
cfg.mkdir(mode=0o700)
(cfg/"discord").write_text(hook)
(cfg/"canary.env").write_text("".join(f"{key}='{value}'\n" for key,value in
    zip(("FEED_URL","CANARY_GROUP","CANARY_NAME"),values)))
PY
systemctl daemon-reload
systemctl start tianshi-watch@feed.service
systemctl enable --now tianshi-watch@feed.timer tianshi-watch@watchdog.timer
systemctl list-timers 'tianshi-watch@*'
