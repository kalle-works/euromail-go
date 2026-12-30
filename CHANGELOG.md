# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Checkout takes the buyer's country, which the API now asks for with an account's first purchase: `Country`, `CompanyName`, `TaxNumber` and `BillingPeriod` on `CheckoutParams`. Outside the EU, Norway, Iceland and Liechtenstein, paid plans are sold only to businesses, so the business name and tax number are required there. The billing period can be set too.

## [0.6.0] - 2026-12-25

### Changed

- Breaking: `DomainAnalytics.OpenRate` and `ClickRate` are now `*FlexFloat64` and can be `nil`. The API returns `null` when no delivered mail to that domain had open or click tracking, because 0% would say nobody opened it. This changes the field's type, so code that reads these fields needs updating.

### Added

- `DomainAnalytics.OpensTracked` and `ClicksTracked` show how many delivered emails each rate is out of. They are `nil` when not known for every day in the period.
- `AnalyticsData` gains the names the API returns, such as `TotalSent`, `TotalDelivered`, `DeliveryRatePct` and `OpenRatePct`. A rate is `nil` when it is not known. The older fields stay.
- `Client.SetAccountTracking` and `AccountTracking`: set the account's default open and click tracking. `Account` gains `OpenTracking` and `ClickTracking`.
- `Client.UpdateSendingSubdomain` and `Domain.SendingSubdomain`: change and read a domain's sending subdomain.
- `Client.UpdateMailbox` and `AgentMailbox.SkipSpamWebhooks`: choose whether a mailbox skips webhooks for spam.
- `InboundEmail` and `MailboxMessage` gain `SenderHostname`, `SenderHostnameStatus`, `SenderHELO`, `SenderService`, `SenderCountry` and `SenderCountryName`: what is known about the server that sent the message.

## [0.5.0] - 2026-12-07

### Added

- `Client.UpdateDomain` and `UpdateDomainParams`: change a domain's settings with `PATCH /v1/domains/{id}`. Only fields that are set are sent.
- `Domain.RequireTLS`: whether mail from the domain is never sent in plain text. `false` when the server omits it.
- `Client.ReplyToThread` and `ReplyToThreadParams`: reply into a mailbox conversation, answering its newest message.
- `Client.SendMailboxMessage` and `SendMailboxMessageParams`: send a new message from a mailbox, optionally continuing one of its conversations with `ThreadID`.
- `IdempotencyKey` on `ReplyToMessageParams`, `ReplyToThreadParams` and `SendMailboxMessageParams`. A retry with the same key and the same request within 7 days returns the first send instead of sending again; the same key with a different request fails with a 409 `*EuroMailError`.
- `MailboxReplyResult` gains `CC`, `ThreadID`, `MailboxMessageID` and `Recorded`, and is now returned by all three mailbox send methods.

## [0.4.0] - 2026-10-28

### Added

- `Domain.DetectedProvider`: the DNS host detected for the domain (for example `"cloudflare"`), or `nil` until the first DNS check.

## [0.3.0] - 2026-09-04

### Added

- Native agent mailbox support: `CreateMailbox`, `ListMailboxes`, `GetMailbox`,
  `DeleteMailbox`, `ListMailboxMessages`, `DeleteMailboxMessage`.
- Long-poll lease/ack/nack methods: `WaitForNextMessage`, `AckMessage`,
  `NackMessage`. `WaitForNextMessage` returns `(nil, nil)` on HTTP 408 so
  polling loops can simply continue on timeout.
- Types: `AgentMailbox`, `MailboxMessage`, `LeasedMessage`,
  `CreateMailboxParams`, `ListMailboxMessagesParams`.
- Agent mailbox parity methods: `ReplyToMessage`, `ListMailboxThreads`,
  `GetMailboxThread`, `SearchMailboxMessages`, `UpdateMessageLabels`,
  `GetMessageAttachmentURLs`, `ListMailboxContacts`, `GetMailboxAnalytics`,
  and `UpdateAutoResponder`.
- Types: `ReplyToMessageParams`, `MailboxReplyResult`, `MailboxAttachmentURL`,
  `MailboxContact`, `MailboxAnalytics`, `UpdateAutoResponderParams`,
  `AutoResponderConfig`. `MailboxMessage` gains threading (`InReplyTo`,
  `ReferencesHeader`), attachment (`AttachmentsStored`, `AttachmentsMetadata`),
  classification (`Classification`, `ClassificationConfidence`, `ClassifiedAt`),
  and lease (`LeasedUntil`, `LeaseToken`) fields; `AgentMailbox` gains
  `WebhookFilters`, `AutoResponderEnabled`, and `AutoResponderRules`.
- README rewritten with native SDK examples in place of the raw `net/http`
  snippet.
- `SendAt`, `Stream`, `Tracking`, and `Transactional` fields on
  `SendEmailParams` (and `Tracking`/`Transactional` on `BroadcastParams`).
  `Transactional` defaults to `true` when left `nil` on `SendEmail`/`SendBatch`
  (unlike `SendBroadcast`, which defaults to the account setting — a broadcast
  targets a contact list and is typically marketing mail).
- `VerifyWebhookSignature` verifies the `X-Euromail-Signature` header on a
  webhook delivery (`t=<unix_ts>,v1=<hex_hmac>` over `"<ts>.<raw_body>"`,
  constant-time compared, 5-minute default tolerance) and returns the
  timestamp it was signed at. Sentinel errors
  (`ErrWebhookSignatureMissingTimestamp`, `ErrWebhookSignatureMissingSignature`,
  `ErrWebhookSignatureExpired`, `ErrWebhookSignatureInvalid`) let a caller
  distinguish failure reasons with `errors.Is`.
- `ImportSuppressions` / `ExportSuppressions`: bulk-import up to 10,000
  addresses in one call and export the full suppression list as CSV. New
  `ImportSuppressionsParams` / `ImportSuppressionsResult` types.

### Changed

- `EuroMailError` gained `Type` and `DocsURL` fields (from the API's error
  envelope) and a `RequestID` (from the `X-Request-Id` response header).
  Validation failures are now classified by error code/type rather than
  HTTP status alone, since the API can return a validation failure as either
  `400` or `422` depending on the endpoint.

## [0.1.0] - 2026-04-13

### Added

- Initial Go SDK for the euromail transactional email API.
- `NewClient` constructor with functional options (`WithBaseURL`, `WithTimeout`, `WithHTTPClient`).
- Email sending, listing, and retrieval (`SendEmail`, `ListEmails`, `GetEmail`, `GetEmailLinks`).
- Domain management (list, get, add, verify, delete).
- Contact list and subscriber management.
- Newsletter sending and listing.
- Template management (create, list, get, update, delete).
- API key management.
- Sub-account support.
- Webhook management.
- Inbound email and routing support.
- Suppression list management.
- Dead letter queue access.
- Analytics and insights (`GetAnalytics`, `GenerateInsights`).
- GDPR data export and deletion.
- Signup form management.
- Billing and account information.
- Audit log access.
- Email validation.
- Comprehensive README with usage examples.
