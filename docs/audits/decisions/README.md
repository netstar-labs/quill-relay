# Decision ledger: index

A held item is a change the audit would not make on its own, because it alters behaviour, a guarantee, an exit code or an output
shape, or because it needs a decision only the owner of the repository can make. Each entry in the ledger has a recommended answer
and the fix written out, so that approving it is a matter of saying yes; where the owner has answered, the answer and its date are
recorded, and so are the fix commit and the outcome of the skeptic that attacked the fix.

`stage2-owner-decisions.md` holds this stage's items: wave 1 (18 items, answered 2026-11-17), wave 2 (A3 and A6: 17 held items and 5 raised by the fixes, answered 2026-11-18) and wave 3 (A5, silent degradation: 15 held items and one whose fix was rejected after a rework, 16 entries, answered 2026-11-24). 56 entries in all, all answered. The 40 of waves 1 and 2 are applied, except that A4-7 is applied in part: whether to rewrite the four attribution commits is still the owner's call. **Of the 16 entries of wave 3 the owner took the recommended answer of every one on 2026-11-24 and asked for the fixes: 14 are applied, in 15 commits, each with its fix-skeptic's outcome (FIXED-VERIFIED; A5-2 only on its third attempt, after two rejections for documents), and 2 are not applied and stay open for the owner: A5-26 (the fix was rejected by its fix-skeptic) and A5-12 (hold: a minimum interval the recommended answer relies on is not documented).** So 54 of the 56 are applied and 2 are open. The items the earlier passes held for the owner, and what the owner decided, are in
[the second pass record](../passes/a1-rounds-2-and-3/audit-second-pass.md) ("What the owner decided" and "What is open on purpose")
and in [the first pass followups](../passes/a1-round1/audit-followups.md).

The numbered decisions the records cite (decision 82, and so on) are a different list: [docs/design/decisions.md](../../design/decisions.md).
