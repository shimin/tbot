# Review of gitlab.com/tehidev/go/tbot v1.32.0

Base e788efd9f6bdf1a4a29cd7ed08248af82f76fb2f, MIT, original copyright and history retained.

| Priority | Scenario | Correction and regression test |
|---|---|---|
| High | Poller.Stop races the read loop and blocks on long polls | Child context for the built-in client and cancellable retry delays. TestPollStopAnd429 |
| High | Transport errors expose credential-bearing request URLs | Return a safe error, preserve context cancellation, extract Telegram retry_after without repeating writes. TestPollStopAnd429 |
| High | Failed checkpoint advanced the Telegram offset | Retry checkpoint before requesting the next batch. TestOffsetRetry |
| High | Chatless inline callbacks panic in Queue or Runtime | Ignore updates without a chat in these chat-only components. TestQueueWake |
| High | Arrival between empty peek and worker exit can remain queued indefinitely | Mark the busy worker for another pass, serialize shutdown and registration, make Stop repeatable. TestQueueWake |
| High | Per-chat lock removed while another caller waits on it | Keep lock until all owners and waiters exit. TestChatExclusion |

Run go vet ./... and go test -race -count=5 ./... without any live bot credentials. Existing live examples are opt-in. The built-in in-memory queue is not crash-durable. Applications must use durable storage and idempotent handlers. A custom BotClient still needs bounded GetUpdates calls. Persisted queues must report queued chat IDs on restart. A failed handler leaves the item for another wakeup or restart. This review covers the ingestion and lifecycle paths, not every Telegram API method.
