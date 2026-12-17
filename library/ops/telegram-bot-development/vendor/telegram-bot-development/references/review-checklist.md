# Reviewing a bot before it ships (or auditing someone else's)

## 1. Updates and delivery (`updates-and-delivery.md`)

- [ ] Exactly one consumer per token; no polling against a webhook-enabled token.
- [ ] Webhook verifies `X-Telegram-Bot-Api-Secret-Token` in constant time.
- [ ] The webhook acknowledges fast; work runs off the request path.
- [ ] Handlers are idempotent on `update_id`; side effects (messages, charges, grants) cannot happen twice.
- [ ] `allowed_updates` lists every update type the code handles, including opt-in ones.
- [ ] Per-chat ordering preserved where conversations need it; graceful shutdown in place.

## 3. Security and data (`security-and-privacy.md`)

- [ ] Token only in server-side secrets; not in logs, errors, client code or file URLs handed out.
- [ ] Mini App `initData` validated on the server with an age bound; sessions short-lived.
- [ ] Callback data, payloads and all user input validated; authorization re-checked server-side for every action.
- [ ] Group permissions checked from Telegram, not from message content.
- [ ] Privacy policy matches what is stored; data minimal, deletable on request, encrypted at rest.
