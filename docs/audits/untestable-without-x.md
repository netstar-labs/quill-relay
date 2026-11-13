# What the tests cannot show, and why

*Each entry names the claim, what a test would need, and what stands in for it. Seeded in phase 2; every later
phase adds to it.*

| Claim | Needs | What stands in |
|---|---|---|
| G1 across a **power loss**: an acknowledged record survives the relay host losing power | A machine that can be cut, or a block device that drops unsynced writes | The relay acknowledges only after quill's `Sync` returns, and tests T5 and T6 show that ordering under injected failures and `SIGKILL`. That a synced record survives power loss is quill's guarantee, tested there on real hardware. |
| A checkpoint **altered by someone who can write the relay's state directory**, with a valid checksum, a sequence at or below the head, and wrong marks, is not detected | Nothing a test can add: the file is self-consistent | The state directory is created 0700 and holds nothing a client supplies. Whoever can write it can write the logs too. A checkpoint that is damaged, another log's, or ahead of the log is caught (T7). |
| A topic log with **the same quill ID but a different history**, whose head is at or above the checkpoint's sequence | A log from another lineage carrying the same ID, which an ordinary restore does not produce | The ordinary restores are covered. The log alone restored to an older state leaves the checkpoint ahead of it, and the checkpoint is ignored and removed (T7). The whole root restored together is consistent: records acknowledged after the backup are gone, and show as stream gaps when their senders next send. The rule for operators, for the user guide (phase 7): restore the root as a whole, or delete `<root>/.relay/*.checkpoint` with it. |
| The **reopen retry loop** when the log cannot be reopened (the disk is still failing) | A storage seam under quill's `Open` that fails for a while | The loop is small and its success path is tested (T5, T9). Coverage of `server` is 90.7%; the uncovered lines are this loop's retry branch and error returns of `os` calls. |
