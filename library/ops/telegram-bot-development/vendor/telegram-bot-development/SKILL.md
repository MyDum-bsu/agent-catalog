# Telegram bot development on the current Bot API

The skill is framework-neutral and version-neutral on purpose: it never assumes a Bot API version or a library. Work in whatever library the project already uses; the docs decide what exists, the installed library decides what the project can call.

## Ground rules that hold across versions

These change rarely; each has a reason and a reference with the detail. Still confirm the specifics (limits, parameter names) on the method pages.

- **Delivery is at least once.** Webhooks retry, pollers re-read after a crash. Make handlers idempotent on `update_id` and side effects safe to repeat. → `updates-and-delivery.md`
- **One consumer per token**, and a webhook that verifies its secret header and answers fast, doing the work afterwards. → `updates-and-delivery.md`
- **Subscribe to what you handle.** `allowed_updates` excludes some update types by default and keeps the previous setting when omitted. → `updates-and-delivery.md`

- **The token is the bot.** Server-side only; never in logs, client code or file URLs you hand out. → `security-and-privacy.md`

## How to present the work

- Write code in the project's own library and style, with the method names the library uses (camelCase in JS, snake_case in Python…), but parameters exactly as the current docs define them.
- When you use something introduced recently or replaced recently, say so in a short comment or in the answer, with the docs page — the next reader's memory is stale too.

- For product questions, give each option with what it gives, what it costs and what it locks in, and recommend one.
- Build what was asked. The extras these references recommend (a Stop button, topics, splitting long answers, extra handlers) go into the answer as options with their cost, unless the task asks for them — each one is code the owner has to keep.
