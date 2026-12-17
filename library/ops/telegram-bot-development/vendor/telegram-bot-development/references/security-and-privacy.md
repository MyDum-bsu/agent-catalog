# Security and privacy

## Inbound requests are untrusted until proven otherwise

- **Webhook:** check the `X-Telegram-Bot-Api-Secret-Token` header against the `secret_token` you set, in constant time; reject without detail. The header is the documented check (`method setWebhook`); an IP allow-list is at most an extra layer.

- **Callback data, deep-link payloads, inline queries, web_app_data:** all user-controlled. Validate shape and size, and re-check authorization on the server for every action — a modified client can send any callback data to any of your messages.

- **Formatting:** text you did not write must be escaped for the parse mode you use (`page bots/api/formatting`), or sent without a parse mode, or as explicit entities — otherwise a stray character breaks the message or injects a link.

## Authorization in chats

- In groups, check rights from Telegram, not from what the message claims: `getChatMember` / `getChatAdministrators` for the user, and the bot's own rights before relying on them. Cache briefly and re-check on sensitive actions; rights change without notice to you (the `my_chat_member` and `chat_member` updates tell you, if you subscribed — see `updates-and-delivery.md`).
- Anonymous admins and channels act as a chat (`sender_chat`); decide explicitly what they may do.
- Isolate users in your own data: every query is scoped by the verified user/chat from the update, never by an id that came from client input.

## Abuse and resource safety

- Rate-limit per user what costs you money or Telegram quota (LLM calls, broadcasts, lookups); answer the limit in plain words.
- Bound everything a user controls: message length you process, number of items, file sizes before you download (check sizes in the update first), time per job.
