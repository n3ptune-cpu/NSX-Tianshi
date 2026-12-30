# Independent feed warning

The independent watcher sends red warning and green recovery embeds marked **Tianshi · Independent watcher**. They report the feed or scheduler and the original alert time. Native service embeds use **Tianshi · Uptime**. Keep the two webhook credentials separate.

To update an existing installation, transfer the reviewed watch_status.py to a private directory on the watcher host. Run `install -o root -g root -m 0644 watch_status.py /opt/tianshi-watch/watch_status.py` from that directory. The next one-shot run uses the new code. Keep the existing state files, credentials and timers.

Use an independent Linux host with systemd credentials, Python 3.11+, synced time and trusted HTTPS access to the feed and Discord. Use a dedicated test webhook. Copy the watch archive into a private directory and extract it. Run inside its deploy directory as root from an interactive terminal.

```sh
bash install-watch.sh https://status.example.org/status.json Public 'Synthetic canary'
```

Replace all three arguments. The installer checks the feed first, prompts for the webhook without echo, and refuses to replace an existing configuration. The webhook stays in a root-only file delivered by systemd. The feed runs every minute. Two failures open an incident and one success closes it. Failed Discord deliveries retry on the next run. An undelivered warning goes first, with recovery on a subsequent healthy run. A crash during delivery can duplicate a message.

## Rehearsal

1. Inspect `journalctl -u tianshi-watch@feed.service -n 12` for a healthy baseline. For a synthetic failure, temporarily change CANARY_NAME in /etc/tianshi-watch/canary.env to a nonexistent label. Confirm warning receipt after two runs. Restore the exact label and confirm recovery.
2. Stop only the feed timer with `systemctl stop tianshi-watch@feed.timer`. The separate watchdog checks the last run every minute and warns at 150 seconds or older. Restart with `systemctl start tianshi-watch@feed.timer` and confirm recovery. A stopped host or shared systemd outage requires an external heartbeat monitor.
3. During an authorised staging drill, stop only the synthetic publisher and verify the stale feed warning and recovery after restart. Record actual recipient confirmation privately. Check both unit logs for delivery errors. A green timer alone does not establish Discord receipt.

To disable both timers run `systemctl disable --now tianshi-watch@feed.timer tianshi-watch@watchdog.timer`. State and configuration remain on disk.
