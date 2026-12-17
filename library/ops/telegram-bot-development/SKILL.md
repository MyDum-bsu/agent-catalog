---
name: telegram-bot-development
description: Design and review Telegram bot webhook delivery, retries and authorization boundaries.
---

# Telegram bot development

Identify the bot's delivery mode, supported update types and installed library version. Check the [API assumptions](vendor/telegram-bot-development/SKILL.md) against the version in use before relying on a parameter or limit.

Trace one update from receipt to its visible result. For a webhook, check [inbound authentication and authorization](vendor/telegram-bot-development/references/security-and-privacy.md) before accepting input. Locate the durable handoff, the acknowledgment and the [deduplication boundary](vendor/telegram-bot-development/references/updates-and-delivery.md). Verify that retrying an update cannot repeat a user-visible effect.

Apply the [review checklist](vendor/telegram-bot-development/references/review-checklist.md) to synthetic updates. Cover missing authentication, repeated delivery, interrupted processing and a valid update for the wrong chat. This guide makes no API calls, registers no webhook and sends no messages.
