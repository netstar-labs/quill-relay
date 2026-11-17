# Decision ledger: index

A held item is a change the audit would not make on its own, because it alters behaviour, a guarantee, an exit code or an output
shape, or because it needs a decision only the owner of the repository can make. Each entry in the ledger has a recommended answer
and the fix written out, so that approving it is a matter of saying yes; where the owner has answered, the answer and its date are
recorded, and so are the fix commit and the outcome of the skeptic that attacked the fix.

`stage2-owner-decisions.md` holds this stage's items. It does not exist yet: it is created when the stage 2
audit first holds an item. The items the earlier passes held for the owner, and what the owner decided, are in
[the second pass record](../passes/a1-rounds-2-and-3/audit-second-pass.md) ("What the owner decided" and "What is open on purpose")
and in [the first pass followups](../passes/a1-round1/audit-followups.md).

The numbered decisions the records cite (decision 82, and so on) are a different list: [docs/design/decisions.md](../../design/decisions.md).
