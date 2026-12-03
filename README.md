# grambot

A group management bot for Telegram, in the spirit of the classic tgbot -
but built fully in Go on [go-gram](https://github.com/shamilhabeebnelli/go-gram),
our own MTProto client. No Bot API server: the bot talks MTProto directly.

## Features

- Moderation: `/ban` `/unban` `/kick`, `/mute` `/unmute` (reply, @username or id)
- Warnings: `/warn` `/warns` `/resetwarns` - auto-ban at 3 warns
- Notes: `/save` `/get` `#tag` `/clear` `/notes`
- Greetings: `/welcome on|off [text]`, greets members who join or are added
- Rules: `/setrules` `/rules`
- Info: `/start` `/help` `/id`
- Owner override: ids in `GRAMBOT_OWNERS` count as admins everywhere

## Run

```sh
export GRAMBOT_API_ID=123456          # from https://my.telegram.org
export GRAMBOT_API_HASH=abcdef...
export GRAMBOT_BOT_TOKEN=123:ABC...   # from @BotFather
export GRAMBOT_OWNERS=123456789       # optional, comma separated
grambot
```

The MTProto session lives in `grambot.session` (`GRAMBOT_SESSION`), chat data
in `grambot.json` (`GRAMBOT_DB`). Set `GRAMBOT_SESSION_PASSPHRASE` to encrypt
the session file.

## Layout

- `main.go` - config and startup
- `internal/core` - the bot type: identity, admin checks, moderation actions
- `internal/modules` - command modules
- `internal/store` - the JSON file database

go-gram is vendored under `vendor/`, so the build needs no network access.

## License

GPL-3.0 (see COPYING) with LGPL-3.0 (see COPYING.lesser), Copyright Shamil Habeeb Nelli.

Made by Nelli.
