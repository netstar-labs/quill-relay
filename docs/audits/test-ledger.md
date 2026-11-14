# quill-relay — test ledger

*Which test can falsify which guarantee. The T-numbers are [build-prompt.md](../design/build-prompt.md)'s, the
G-numbers [scope.md](../design/scope.md)'s. A test is named by its function; the package is in brackets. What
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
| T25 | The live tier | `TestLive` [live]; runs are recorded in [live-integration.md](live-integration.md) |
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

## How the tests were themselves tested

After each phase the phase's code was changed by script, one fault at a time, and the suite run against each:
a check removed, a comparison turned, a bound lifted, a step skipped. A fault no test noticed was either
shown to change nothing or was closed with a new test.

| Phase | Faults tried | Not noticed, and why |
|---|---|---|
| 1–4 | counted at each phase's stop, and not kept here | each closed with a test or shown to change nothing |
| 5 | 17 | none |
| 6 | 61 | three: two changed nothing (redundant code, one of them then removed); one is the state directory's owner check, which only differs when run as root ([untestable-without-x.md](untestable-without-x.md)) |
| 7 | 37 | one: `quill-relay commit` taking a consumer that is ahead of its log (the `Rewind` option). The relay's side and the library's are tested (`TestConsumerRoutes` [server], `TestConsumerOptionsReachTheRelay` [client]); the command passing the option on is not, because it needs a topic log restored under a running relay |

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
