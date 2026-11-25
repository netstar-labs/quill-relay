# quill-relay — test ledger

*Which test can falsify which guarantee. The T-numbers are [build-prompt.md](../../design/build-prompt.md)'s, the
G-numbers [scope.md](../../design/scope.md)'s. A test is named by its function; the package is in brackets. What
no test can show is in [untestable-without-x.md](untestable-without-x.md).*

## By test number

| # | What it shows | Tests |
|---|---|---|
| T1 | Every format, byte for byte | `TestGoldenEnvelope` [envelope]; `TestGoldenAppendRequest`, `TestGoldenAck`, `TestGoldenFrames`, `TestGoldenErrorBody`, `TestGoldenCheckpoint` [wire]; `TestGoldenToken`, `TestGoldenKeyFile`, `TestGoldenBindingsFile` [keys] |
| T2 | No decoder panics, allocates from a claim, or accepts trailing bytes | `FuzzDecode` [envelope]; `FuzzDecodeAppendRequest`, `FuzzDecodeAck`, `FuzzDecodeFrames`, `FuzzDecodeError`, `FuzzDecodeCheckpoint`, `FuzzDecodeControl`, `TestEveryPrefixAndEveryTrailingByteIsRefused`, `TestADeclaredCountAllocatesNothing` [wire]; `FuzzParseToken` [keys] |
| T3 | Implicit sequences and their ceiling | `TestImplicitSequencesAndTheirCeiling` [wire] |
| T4 | A duplicate request, in turn and 16 at once, is stored once | `TestDuplicateRequestsAreStoredOnce` [server] |
| T5 | Storage fails between append and sync; the retry is stored once and acknowledged only when durable | `TestAStorageFailureBetweenAppendAndSyncStoresOnce`, `TestACancelledWaitIsNotAnAcknowledgement` [server] |
| T6 | The relay killed at random points, 1,000 times, in process and over the network | `TestAKilledRelayStoresEveryAcknowledgedRecordOnce` [server]; `TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` [client] |
| T7 | The table is rebuilt from the log; a checkpoint ahead of the log, damaged or another log's is not trusted | `TestTheTableIsRebuiltFromTheLogWhateverTheCheckpointSays`, `TestALogThatIsNotTheRelaysIsRefused`, `TestACheckpointThatCannotBeWrittenIsOnlyAWarning` [server] |
| T8 | A rebuild across a retention gap marks the topic and starts | `TestARebuildAcrossARetentionGapIsMarkedIncomplete` [server] |
| T9 | A failed log is reopened and rebuilt; retries are stored once | `TestAFailedLogIsReopenedAndRetriesAreStoredOnce` [server] |
| T10 | The status table, row by row | `TestStatusTableRowByRow`, `TestStorageErrorsAreNever4xxAndClientErrorsNever5xx` [server] |
| T11 | Every bound is hit and refused as documented | `TestConcurrencyBounds`, `TestAnOversizedBodyIsNotBuffered`, `TestTheConnectionBound`, `TestTheConnectionBoundPerAddress`, `TestAConnectionThatDoesNotAuthenticateIsClosed`, `TestSlowClientsAreCutOff`, `TestReadBounds`, `TestLeases`, `TestTheEnrolmentRateLimit` [server]; `TestTheBindingsAreBounded`, `TestTheFileIsFullAtMaxEntries` [keys] |
| T12 | A full stream table evicts only idle streams | `TestAFullStreamTableEvictsOnlyIdleStreams`, `TestStreamsExpireAtTheCheckpoint`, `TestAnEvictionIsLogged` [server]; `TestRoomAndEviction` [streams] |
| T13 | The client's retries: `Retry-After` both ways, 413 halving, 4xx permanent, 5xx backoff, a lost answer | `TestRetryAfterInSecondsAndAsAnHTTPDate`, `TestA413HalvesTheBatch`, `TestA4xxIsPermanent`, `TestA5xxBacksOffAndIsRetried`, `TestAResponseDroppedAfterDurableIsRetriedAndDeduplicated`, `TestAnAckThatDoesNotCoverTheRequestIsNotAnAcknowledgement` [client] |
| T14 | A full buffer with the relay down is backpressure, and nothing is dropped silently | `TestAFullBufferWithTheRelayDownIsBackpressure`, `TestAFullBufferWithTheRelayUpWaits`, `TestCloseReportsWhatItCouldNotDeliver` [client] |
| T15 | Gaps over the wire, by retention and by a hole | `TestGapsOverTheWire` [client]; `TestReadRoutes` [server] |
| T16 | Leases: exclusive, expiring, required for a commit | `TestLeases`, `TestALeasePastItsTimeIsDeadBeforeItsTimerRuns`, `TestConsumerRoutes` [server]; `TestConsumerLease` [client] |
| T17 | A remote protected consumer holds retention; `ConsumerTTL` releases it | `TestARemoteProtectedConsumerHoldsRetention` [client] |
| T18 | A remote commit survives the relay's kill | `TestARemoteCommitSurvivesARelayKill` [client] |
| T19 | Edge retention and the shipper: protection holds, caps and `ConsumerTTL` produce a gap at both ends | `TestEdgeRetentionAndTheShipper` [ship] |
| T20 | A wiped edge is a new stream; a restored one stops the shipper until a reset | `TestRewind`, `TestARewindSeenInAnAckStopsTheShipperBeforeItCommits` [ship]; `TestStreamReset`, `TestAResetSurvivesARebuild`, `TestAResetThatCannotBeMadeDurableIsUndone` [server] |
| T21 | A shipper killed between ack and commit resends, and is deduplicated | `TestAShipperKilledBetweenAckAndCommitResendsAndIsDeduplicated` [ship] |
| T22 | No plaintext, at either end | `TestTheClientRefusesPlaintext` [client]; `TestTheServerHasNoPlaintextPath` [server] |
| T23 | Authentication: the oracle test with its control, TLS invariants, access per operation, revocation with no restart, refusals under a budget | `TestAForgedCertificateDoesNotRevealEnrolment`, `TestVerifyConnectionRunsBeforeProofOfPossession`, `TestTheTLSConfigurationInvariants`, `TestAccessRulesPerOperation`, `TestRulesAnswerEachQuestion`, `TestAnAccessFileIsStrict`, `TestRevocationNeedsNoRestart`, `TestUnenrolledKeysAreRefusedAlikeAndLoggedUnderABudget`, `TestUnreadableBindingsAreA503NotA401`, `TestNewRefusesAFakeAuthenticatorOutsideATest` [server]; `TestTheClientTLSConfigurationInvariants`, `TestTheClientRefusesAnImpostorShowingTheRelaysKey` [client]; `TestKeysOfSmallOrderAreRefused`, `TestThePeerCheckJudgesShapeOnly` [keys]; `TestABuiltProgramCannotUseAFakeAuthenticator` [quill-relayd] |
| T24 | A principal sees its own streams and topics only | `TestAPrincipalSeesOnlyItsOwnStreamsAndTopics`, `TestAKeyedPrincipalSeesOnlyItsOwnStreamsAndTopics`, `TestTheConsumersAPrincipalIsShown` [server] |
| T25 | The live tier | `TestLive` [live]; runs are recorded in [live-integration.md](../passes/live-integration.md) |
| T26 | Enrolment, all nine cases | `TestEnrolmentByToken`, `TestEveryTokenThatCannotBeRedeemedGetsTheSameAnswer`, `TestConcurrentEnrolmentsBindExactlyOneKey`, `TestTheBoundKeyIsTheHandshakeKey`, `TestATokenForAnotherRelayKeyIsNotSentToThisOne`, `TestAMissingKeyFileIsAnErrorNotANewKey`, `TestAClientRotatesItsKey`, `TestTheEnrolmentRateLimit`, `TestTheRelayKeyRotatesWithTwoPins` [server]; `TestATokenIsSingleUseAndExpires`, `TestARefusalIsUniformAndWritesNothing`, `TestConcurrentRedemptionsBindExactlyOneKey`, `TestRevocationIsSeenAtOnceByEveryStore`, `TestRotationRetiresTheOldKeyAfterTheGrace`, `TestRevokingAKeyRevokesTheKeysItWasRotatedTo`, `TestAKeyFileIsNeverMadeByAccident`, `TestABindingsFileThatCannotBeUsedIsNeverAnEmptyOne` [keys]; `TestEnrolWhenTheAnswerIsLost`, `TestThePinsFollowTheRelay` [client]; `TestTheLifeOfAKey` [quill-relay] |

## By guarantee

| Guarantee | Falsified by |
|---|---|
| G1 An acknowledged record is durable | T5, T6, T9, T25 |
| G2 A stream record is stored at most once | T4, T5, T6, T9, T21, T25 |
| G3 Never acknowledged unless durable; storage failure is 5xx | T5, T9, T10 |
| G4 Stream order is central order within a stream | T4, T6, T25 |
| G5 The shipper delivers every edge record, or reports the loss at both ends | T19, T25 |
| G6 Rewind is never silent | T20, T25 |
| G7 Remote reads never skip a gap | T15 |
| G8 A remote commit is durable against a process crash | T16, T18, T25 |
| G9 Every resource a client can grow is bounded | T2, T11, T12, T14 |
| G10 The status tells the client whether to retry | T10, T13 |

## Outside the T-numbers

| What | Tests |
|---|---|
| Reload of topics and limits (decision 26) | `TestReloadAddsAndRemovesTopics`, `TestReloadChangesLimits`, `TestATopicRemovedWhileItsLogReopensStaysClosed` [server]; `TestTheDaemonServesReloadsAndStops` [quill-relayd] |
| The daemon and its configuration | `TestUsageCheckAndStartupErrors` [quill-relayd]; `TestEveryFieldOfTheFileIsUsed`, `TestEveryFieldIsDocumented`, `TestTheFileIsStrict`, `TestTheLoggerGivenToQuillNeverBlocks` [config] |
| The commands | `TestUsageAndErrors`, `TestAppendingAndReadingThroughTheCommand`, `TestTheDataVerbsRefuseWrongArguments`, `TestTheReferenceIsCurrent` [quill-relay]; `TestUsageAndStartupErrors` [quill-ship] |
| Strict JSON request bodies (decision 78) | `TestControlBodiesAreStrict`, `TestAStreamIDOfTheWrongLengthIsMalformed` [server]; `TestControlBodies` [wire] |
| What runs after something has gone wrong: key-file creation where the directory cannot hold a hard link, a rotation that cannot write the key file, the adopted tail with no segment file, the reload statistic over several listeners (wave W4, L1-4) | `TestCreateWhereTheDirectoryCannotHoldALink` [keys]; `TestARotationThatCannotWriteTheKeyFileKeepsTheBoundKey`, `TestSyncNewestSegmentWithNoSegmentIsAnError`, `TestReloadsGivesTheShortestTimeoutOfSeveralListeners` [server] |
| Boundaries of the read, reload and shipper guards (W4, L1-51 to L1-53): records per read cut where bytes do not bind; `Reload` refusing a wait equal to the running write timeout; `Run` refusing a consumer one record past the edge log's next sequence and shipping from one at it | `TestReadBounds` [server]; `TestAReloadCannotRaiseWaitPastTheRunningWriteTimeout` [server]; `TestAConsumerOneRecordPastTheEdgeLogsNextSequenceIsNotShippedFrom`, `TestAConsumerAtTheEdgeLogsNextSequenceIsShippedFrom` [ship] |
| Requests that begin together on one client share the first one's connection (W4, L1-19) | `TestRequestsThatBeginTogetherShareOneConnection`, `TestRequestsThatBeginTogetherDoNotDialOneAfterAnother`, `TestAWaitingRequestDoesNotHoldTheOnesThatBeginAfterIt`, `TestAWaitingRequestEndsWithItsContext` [client] |
| A read answer is the records' frames whatever the sizes, and its buffer never exceeds `read_bytes` (W4, L1-16) | `TestScanFramesAreTheRecordsFramesWhateverTheSizes`, `TestScanAnswerCapacityStaysWithinReadBytes` [server] |
| An error body's message and code are cut between characters (W4, L1-47) | `TestEncodeErrorCutsTheMessageOnARuneBoundary` [wire] |
| The stream table's remembered least-recently-used stream agrees with a plain scan (W4, L1-14) | `TestVictimCacheAgreesWithAScan` [streams] |

## The tests known to be timing-sensitive

Three tests predate the stage 2 audit as known to fail under contention. Wave W4's L1 examined each, ran it alone 50 times per condition, and changed it where the cause was found; no timeout was lengthened. The rates are macOS, `02d957f`, in the L1 record ([passes/verification-optimization.md](../passes/verification-optimization.md), section 3.4).

| Test | What L1 found | State |
|---|---|---|
| `TestReadBounds` [server] | Read the waiting count once straight after `Close` on a handler that `Close` does not drain: 35 of 50 failures at `GOMAXPROCS=1` (plain), 9 of 50 under `-race`; 0 of 50 alone at 10 CPUs. A defect of the test, not the relay. Its records-per-read assertion could not fail either (the byte bound bound first) | waits with the repository's `waitFor`, 0 of 50 after (L1-1); records cut pinned (L1-51) |
| `TestStreamAppend` [client] | Did not fail in 300 runs per commit under six conditions; its last case gives a cold TLS connection an absolute 60 ms, and fails only under an injected first-handshake stall | the deadline starts after the connection is set up (L1-3) |
| `TestAKilledRelayOverTheNetworkStoresEveryAcknowledgedRecordOnce` [client] | `bind: address already in use` in 1 of 21 iterations of `go test ./...`, 0 of 50 alone; the relay port was chosen by bind-close-rebind in the ephemeral range; the cause is inferred, not observed | port chosen below the ephemeral range (L1-2); the rate after is not measured |


## How the tests were themselves tested

After each phase the phase's code was changed by script, one fault at a time, and the suite run against each:
a check removed, a comparison turned, a bound lifted, a step skipped. A fault no test noticed was either
shown to change nothing or was closed with a new test.

| Phase | Faults tried | Not noticed, and why |
|---|---|---|
| 1–4 | counted at each phase's stop, and not kept here | each closed with a test or shown to change nothing |
| 5 | 17 | none |
| 6 | 61 | three: two changed nothing (redundant code, one of them then removed); one is the state directory's owner check, which only differs when run as root ([untestable-without-x.md](untestable-without-x.md)) |
| 7 | 37 | none. One was not noticed at first: `quill-relay commit` taking a consumer that is ahead of its log (the `Rewind` option). `TestCommitSetsBackAConsumerAheadOfItsLog` [quill-relay] now fails without it |
| Stage 2, W4 L1 (a sample, not a mutation run) | 12 one-line changes of limit and guard code, chosen by one lens | three: the records-per-read cut (only a test in another package, `quill-relayd`'s, noticed it; `TestReadBounds` could not fail on it, because its byte bound bound first); `Reload`'s wait check at equality; `Run`'s ahead-of-log guard at one record ahead. All three are now pinned (`TestReadBounds`, `TestAReloadCannotRaiseWaitPastTheRunningWriteTimeout`, `TestAConsumerOneRecordPastTheEdgeLogsNextSequenceIsNotShippedFrom` and its control). Not closed: deleting the byte clamp of a client's `max_bytes` (`server/read.go:76`) is still not noticed. The full mutation run is L2's |

## The self-review before the audit

Deduplication, recovery and leases were read again in phase 7 with the questions an auditor would ask. What
that and the phase's measurements found, all fixed:

| Found | By | Fix |
|---|---|---|
| Concurrent requests did not share an fsync as decision 7 assumed: quill starts its flush at the first `Sync` and holds its lock through it | The first baseline run | Decision 75; `BenchmarkIngest` |
| A topic removed while its failed log was being reopened would have had its log opened again and held | Reading `fail` against `Reload` | A closed topic refuses a reopened log; `TestATopicRemovedWhileItsLogReopensStaysClosed`, which fails without the guard |
| A stream ID longer than 32 hex digits panicked the handler (`hex.Decode` panics on a source longer than its room) | A new test of the same pattern in the key code, in phase 6 | Length checked first, in all four places |
| A bindings file written in place, not replaced, was not noticed | A golden test, in phase 6 | Size and modification time compared too |
| With requests sharing a flush, a request whose records reached the disk in the flush that failed the log is acknowledged, where before it got an error | A test that assumed otherwise | Correct as it is (the records are durable: G3); the test now says so |
