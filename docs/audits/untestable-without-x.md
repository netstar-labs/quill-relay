# What the tests cannot show, and why

*Each entry names the claim, what a test would need, and what stands in for it. Seeded in phase 2; every later
phase adds to it.*

| Claim | Needs | What stands in |
|---|---|---|
| G1 across a **power loss**: an acknowledged record survives the relay host losing power | A machine that can be cut, or a block device that drops unsynced writes | The relay acknowledges only after quill's `Sync` returns, and tests T5 and T6 show that ordering under injected failures and `SIGKILL`. That a synced record survives power loss is quill's guarantee, tested there on real hardware. |
| A checkpoint **altered by someone who can write the relay's state directory**, with a valid checksum, a sequence at or below the head, and wrong marks, is not detected | Nothing a test can add: the file is self-consistent | The state directory is created 0700 and holds nothing a client supplies. Whoever can write it can write the logs too. A checkpoint that is damaged, another log's, or ahead of the log is caught (T7). |
| A topic **log directory restored from a backup** while the relay is down, to a state whose head is at or above the checkpoint's sequence but whose records differ | A backup and restore of the relay host | A restore that leaves the head below the checkpoint is caught and the checkpoint removed (T7). Otherwise the marks are those of the newer log; streams that wrote after the backup have marks above what the restored log holds, and their senders' retries are skipped. Restoring a relay host is an operator procedure: remove `<root>/.relay/<topic>.checkpoint` with the restore, and the table is rebuilt from the restored log. The user guide (phase 7) must say so. |
| The **reopen retry loop** when the log cannot be reopened (the disk is still failing) | A storage seam under quill's `Open` that fails for a while | The loop is small and its success path is tested (T5, T9). Coverage of `server` is 90.7%; the uncovered lines are this loop's retry branch and error returns of `os` calls. |
