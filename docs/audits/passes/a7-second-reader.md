# quill-relay audit: the A7 second reader (the 46 rows MET on a test name)

*A point-in-time record of 2026-12-06. The A7 gap audit ([a7-gap-audit.md](a7-gap-audit.md)) marked 131 yardstick rows MET; 46 of them rest on a test name taken from the
ledger plus a check that the function exists (the sweeper's `[L]`), and the sweeper asked for a second reader. This is that reading, and what closed each row. **Tree read: `main` at
`1fd903c`.** The tests added are on top of `a0814ac`; this record names them by function.*

*Labels. **Verified (reader)** = run by the second reader and re-run by its lead in a fresh worktree. **Reported (reader)** = run by one of the reader's four groups and not re-run by
the lead. **Verified here** = run by the writer of this record, command named in section 4. The reader's evidence (its mutant diffs, logs and group notes) is under `docs/_scratch/`,
which is gitignored, so none of it is in a clone. The yardstick's row texts are there too (`a7-yardstick/yardstick.md`); a row is named here by its number and what it commits to.*

## 1. Outcome

The reader planted small bugs (mutants) in the behaviour each row quotes and ran the tests the sweeper cited. A row is **MET** when a cited test fails every mutant, **WEAK** when a
cited test passes one, **UNMET** when no test tries the commitment, **not testable** when no test can.

| | MET | WEAK | UNMET | Not testable |
|---|---|---|---|---|
| As cited (reader) | 16 | 28 | 1 (Y-103) | 1 (Y-84) |
| After this change | 46 | 0 | 0 | 0 |

The reader's finding that matters most: the `[L]` was not safe. In most WEAK rows another test, which the sweeper did not cite, fails the same mutant, so the loss was citation
accuracy. But 19 mutants passed every test of their package (one more, Y-58's, was caught only by another test's timing), and two of those are in authentication and authorisation (Y-113, Y-53). **The released code has none of these bugs**:
each survivor was a missing assertion, not a missing feature (reported, reader; every mutant is a hand-made change to the code, then reverted).

What closes a row:
- **A new test or assertion**, shown to fail with each surviving mutant applied and to pass without it (verified here, section 4): 20 mutants and 2 planted document errors, in 19 rows.
- **The catching test cited**: where the reader found an uncited test that fails the mutant, that test is now named below, and in the ledger where the ledger's row was the citation.
  Each such catch was re-run here with its mutant applied: 48 mutants, every catching test failed with its mutant and passed without (section 4).
- **Y-84** (links) and **Y-103** (the two refusal tables) became testable: a test now checks every relative link and anchor of the tracked Markdown, and another compares the tables' statuses and codes.

## 2. The rows

"New" names a test or assertion added by this change. "Catches" names an existing test that fails the mutant the cited test passed.

| Y | As cited | What the cited tests missed | Closed by |
|---|---|---|---|
| 5 | WEAK | dropping the shipper's Protect option; committing before the send | catches: `TestAShipperDeliversAnEdgeLog` (protection); `TestARewindSeenInAnAckStopsTheShipperBeforeItCommits`, `TestAnAckOneAboveTheHeadIsARewindAndOneAtTheHeadIsNot` and, on its precondition, `TestAShipperKilledBetweenAckAndCommitResendsAndIsDeduplicated` (ordering) [ship] |
| 6 | WEAK | the start check loosened by one (`HWM > head+1`): no test at all; the ack-site check by one; an empty reset reason | new: `TestARelayMarkOneAboveTheEdgeHeadIsARewindAndAMarkAtTheHeadIsNot` [ship]; catches: `TestAnAckOneAboveTheHeadIsARewindAndOneAtTheHeadIsNot` [ship], `TestStreamReset` [server] |
| 8 | MET (process kill) | the OS-crash clause is not testable, and [untestable-without-x.md](../reference/untestable-without-x.md) says so | MET |
| 18 | WEAK | the `limits.records` lever; "about 9 ms" is a measured figure no test reproduces (document only) | catches: `TestEveryLimitOfTheFileReachesItsOwnServerField`, `TestEveryFieldOfTheFileIsUsed` [config], `TestStatusTableRowByRow` [server] |
| 21 | WEAK | a record's `At` taken from its source time: no test at all (every test reads within a second); `StreamSeq`, `Principal`, `Payload` | new: `TestARecordsAppendTimeIsTheRelaysAndNotTheProducersSourceTime` [client]; catches: `TestAppendingAndReadingThroughTheCommand` [quill-relay], `TestReaderReadsWhatWasAppended` [client]. The sweeper's `TestRecord…` and `envelope.Encode` do not exist |
| 24 | WEAK | two pairs of same-typed fields crossed (`stream_idle`/`checkpoint_interval`, `max_bytes`/`min_free_bytes`): no test at all | new: `TestEveryFieldTheFileMapsLandsInItsOwnDestinationFieldOfTheServerConfig` [config], every field of `Server`, `ServerTopics` and `ServerLimits` set to its own value; catches (the daemon's wiring): `TestTheStateIsLoggedAtTheLowestLevelTheLogKeeps`, `TestAReloadAppliesTheLogLevelOfTheFile`, `TestAReloadToAKeyThatWasNotAnnouncedWarns` and, by hang only, `TestUsageCheckAndStartupErrors` (listen) [quill-relayd] |
| 29 | WEAK | G6's start check (as Y-6); the "stream reset" log line at either end, read by no test | new: the reset line asserted in `TestStreamReset` [server] and `TestAResetIsLoggedByTheShipperAtWarnWithItsReason` [ship]; G6 as Y-6. "Tests first" is a process, not testable |
| 31 | WEAK (narrow) | the checkpoint's `IncompleteAt` is 0 in both goldens | catches: `TestARebuildAcrossARetentionGapIsMarkedIncomplete` [server] |
| 37 | MET | | MET; the second citation, `TestALogThatIsNotTheRelaysIsRefused`, is about non-envelope records |
| 39 | WEAK | the status of a storage fault: the cited test asserts Go errors and never reaches `classify` | catches: `TestStatusTableRowByRow`, `TestStorageErrorsAreNever4xxAndClientErrorsNever5xx`, `TestEveryRouteThatUsesTheLogAnswersReopeningWhileItIsOutOfService` [server] |
| 41 | WEAK | ledger T11 omits the tests of the per-principal lease cap and of six rotations a minute; "memory sampled" holds for the body bound only | catches: `TestAPrincipalBusyLineNamesItsBound`, `TestTheRotationRateLimit` [server], now in ledger T11 |
| 42 | MET | 503 and `Retry-After` pinned only by an uncited test | MET; 503 and `Retry-After`: `TestStatusTableRowByRow` [server] |
| 43 | WEAK | the cited tests cover the Producer only, not the shipper's `Stream` | catches: `TestStreamAppend`, `TestStreamAppendWaitsAsLongAsTheRelayAsksToBeLeftAlone` [client] |
| 44 | MET | an acknowledgement releasing more than the record took: no test at all (the reader counted it outside the quote) | new: the refill assertion in `TestAFullBufferWithTheRelayDownIsBackpressure` [client] |
| 47 | MET | | MET |
| 48 | MET | | MET |
| 49 | MET | | MET |
| 50 | MET | the boundary is Y-6's | MET |
| 51 | WEAK | the relay's dedup on a resend that straddles its mark: the shipper's kill test never makes one | catches: `TestAKilledRelayStoresEveryAcknowledgedRecordOnce`, `TestAppendStoresAcknowledgesAndCountsGaps`, `TestReloadAddsAndRemovesTopics`, `TestStreamReset`, `TestAnEarlierBatchOfARequestThatFailsTheLogReopensIt`, `TestADuplicateAboveALoweredBoundIsNotRefused` [server] |
| 52 | MET | | MET |
| 53 | WEAK | a consume pattern `job-*` matching `xjob-1` (`Contains` for `HasPrefix`): no test at all | new: rows in `TestRulesAnswerEachQuestion` and a row of `accessRoutes` (run by `TestAccessRulesPerOperation`) [server] |
| 54 | MET | | MET |
| 58 | WEAK | the stream table's gap arithmetic; the flush taken under the topic's lock, caught only by `TestConcurrencyBounds`' timing | new: `TestARequestWaitingForItsFlushDoesNotHoldTheTopic` [server]; catches (gaps): `TestAdvanceRecordsGapsAndSetsTheMark` and `FuzzTableOps`' seeds [streams], `TestAppendStoresAcknowledgesAndCountsGaps`, `TestAGapOfOneSequenceIsLogged`, `TestAGapRecordedByAnAppendIsLoggedUnderABudget` [server] |
| 59 | MET | | MET |
| 82 | WEAK | a mark lowered by a reset not shipped again from: no test at all; the user guide's reset-then-reship recipe untested | new: `TestAStreamResetBelowTheShippersOffsetIsShippedAgainFromTheMark` [ship]; an assertion that a lost range is not stored again, in `TestAGapOverARangeTheRelayLostIsAWarnAndIsCounted` [ship] |
| 84 | not testable | nothing checked the links (the reader's script found none broken) | new: `TestEveryRelativeLinkOfTheMarkdownDocumentsLeadsToAFileAndAHeading` [wire] (461 links in 52 files when written) |
| 95 | WEAK | a one-record 413 committed past: no test at all | new: `TestARecordTooLargeForTheRelayStopsTheShipperAtItAndIsNotCommittedPast` [ship] |
| 103 | UNMET | nothing compares the user guide's refusal table with protocol.md's (they agree) | new: `TestTheUserGuidesRefusalTableAgreesWithTheProtocolsStatusTable` [wire] (statuses and codes; the advice columns are prose and not compared); the client's 408 retry: `TestA408IsNotPermanentAndTheProducerSendsAgain` [client] |
| 107 | WEAK | batches half the configured size: no test at all; a raw newline in `-json` | new: `TestABatchFillsToBatchBytes` [ship]; catches: `TestRecordsAreWrittenByHandWrittenLiterals` [quill-relay] |
| 112 | WEAK | a non-canonical varint: under plain `go test` the fuzz targets replay seeds without one | catches: `TestUvarintAcceptsOnlyTheMinimalEncoding` [codec], `TestAppendRequestCountMustMatchTheRecords` [wire], `TestDecodeRefusals` [envelope], now in ledger T2; the reader also saw the fuzz engine find it in about 2 s (reported, reader; not re-run here) |
| 113 | WEAK | the server taking the principal from a request header: no test at all (the keyed test client sends none) | new: `TestThePrincipalIsTheKeysAndNeverAHeaderTheClientSends` [server] |
| 118 | WEAK | a reset answered with nothing written; `last_sum` without zero padding | catches: `TestAResetSurvivesARebuild` [server], `TestSumEncoding` [wire] |
| 119 | WEAK | renewal that accumulates; a renamed `Relay-Lease` header; a 20 s default | catches: `TestALeasePastItsTimeIsDeadBeforeItsTimerRuns`, `TestALeaseThatExpiresDuringACommitClosesItsHandleAfterIt` [server], `TestHeaderNames` [wire], `TestTheDefaultsTheDocsStateAreTheCodesConstants` [config] |
| 124 | WEAK | a storage failure off the append route answered 400: no test at all for the lease take | new: `TestAStorageFailureOpeningAConsumerIs500StorageAndTheCauseIsOnlyInTheLog` [server] (a lease take and a registration); catches: `TestAReadKeepsTheRecordsBeforeAStorageError`, `TestLeases` [server] |
| 125 | WEAK | the cited test asserts status 400 only, for one source | catches: `TestStreamReset`, `TestLeases` [server] |
| 126 | MET | the sweeper's "`Connection: close` not asserted" is wrong: it is | MET |
| 127 | WEAK | the code of the 403 | catches: `TestAPrincipalSeesOnlyItsOwnStreamsAndTopics` [server]. The sweeper's `read_test.go:1096` is another test |
| 128 | WEAK | the rotation refusals: a refusal that says why passed every test; drop the rotation refusal; a retiring key rotating | new: `TestTheRefusalToStartARotationDoesNotSayWhy` [server]; catches: `TestARotationSecretIsRefusedOnceItsKeyHasExpired`, `TestARotationSecretOfAKeyInItsGraceIsRefused`, `TestAKeyCannotRedeemItsOwnRotation`, `TestARetiringKeyCannotStartARotation` [keys], `TestAKeyInItsGraceCannotStartARotation` [server] |
| 129 | WEAK | `unknown_topic` on commit and on the consumer list: no test at all | new: `TestEveryRouteThatNamesATopicAnswersUnknownTopicForATopicThatIsNotThere` [server], over every row of `accessRoutes` |
| 130 | MET | | MET |
| 132 | MET | a local holder's 409 carrying `expires`: no test at all | new: `TestALeaseHeldAnswerForALocalHolderHasNoExpires` [server] (a take, a registration, a deletion) |
| 134 | MET | | MET |
| 135 | MET | | MET |
| 136 | WEAK | a slow upload with a declared length answered 400, not 408: no test at all | new: a declared-length row in `TestASlowUploadCutByTheReadTimeoutIs408` [server]; catches (client): `TestA408IsNotPermanentAndTheProducerSendsAgain` [client] |
| 137 | WEAK | a declared length equal to the limit | catches: `TestAnOversizeBodyIsRefusedBeforeAClientThatExpectsSendsIt` [server] |
| 141 | WEAK | the Go error text in a 500 body: no test at all | new: `TestAStorageFailureOpeningAConsumerIs500StorageAndTheCauseIsOnlyInTheLog` [server]: the message is the fixed one, and the cause is in the log only |

## 3. Caveats

- **A process fault in the reader's runs.** Its four groups shared one script name, and for about a minute a later writer's script ran in place of an earlier one's, reverting a
  mutant mid-run in two worktrees (reported, reader). That can only make a mutant look caught when it was not, or survive when it was caught. Every survivor above was re-run
  whole-package by the reader's lead; every new test was run against its mutant here; every catch cited above was re-run here.
- **Not done:** mutants in the `quill` dependency; the live tier; Y-41's other 20 bounds; most mutants were run once (reported, reader).
- Y-128's new test pins the message `rotation refused` exactly. protocol.md promises the code and that the refusal does not say why; the exact message is stricter than the document.

## 4. What was run here

All in clean worktrees of `main` (`a0814ac`) and of this change, each mutant applied with `git apply` (or, for the two log lines, Warn changed to Debug with `sed`), the tree
checked clean after each revert; `GOWORK=off go test -race -count=1 -run '^…$' ./<pkg>/`.

- **The new tests, against their mutants (verified here).** Each of the 20 mutants (the 19 that no test caught, and Y-58-4a) (Y-6-a, Y-21-a, Y-24-c, Y-24-d, Y-44-d, Y-53-3d, Y-58-4a, Y-82-a, Y-95-d,
  Y-107-d, Y-113-b, Y-124-c, Y-128-e, Y-129-b, Y-129-c, Y-132-d, Y-136-d, Y-141-b, and the reset line at the relay and at the shipper) fails its new test at the intended assertion,
  and the test passes without it. A planted bad code in the user guide's refusal table and a planted broken link in the README fail the two document tests. The new tests that wait
  on something were run five times (`-count=5`) unmutated: all passed.
- **The catching tests (verified here).** 48 mutants of the reader, each against the test named in section 2: every one failed with its mutant and passed without. Three fail
  otherwise than by an assertion on the commitment: Y-5-c's ack-and-commit test on its own precondition, Y-6-c by its test's own 10 s deadline, and Y-24's listen mutant only by
  the package timing out (a hang). Not run: the fuzz engine against Y-112-a; the cited sets of each row (the reader ran them).
- **The gate.** `hack/gate.sh` on this change (the tests at `72f709b`, with these documents in the tree): green on macOS, every package `ok`, every fuzz target run. The new waiting tests again, five times each, while the gate fuzzed: all passed.
