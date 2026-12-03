# grambot

A group management bot for Telegram, in the spirit of the classic tgbot -
but built fully in Go on [go-gram](https://github.com/shamilhabeebnelli/go-gram),
our own MTProto client. No Bot API server: the bot talks MTProto directly.

## Features

- Moderation: `/ban` `/unban` `/kick` `/tban`, `/mute` `/unmute` `/tmute` (reply, @username or id)
- Warnings: `/warn` `/warns` `/resetwarns` - auto-ban at 3 warns
- Admins: `/promote` `/demote` `/adminlist`
- Cleanup: `/purge` (reply to a message), `/del`
- Antiflood: `/setflood <n>` mutes flooding users
- Blacklist: `/addblacklist` `/unblacklist` `/blacklist` deletes matching messages
- Filters: `/filter` `/stop` `/filters` - custom auto replies
- Locks: `/lock` `/unlock` `/locks` (photo, video, audio, voice, document, sticker, url)
- Global bans: `/gban` `/ungban` `/gbanlist` (bot owner)
- Notes: `/save` `/get` `#tag` `/clear` `/notes`
- Greetings: `/welcome on|off [text]`, greets members who join or are added
- Rules: `/setrules` `/rules`
- AFK: `/afk [reason]`, answers mentions of AFK users
- Reports: `/report [reason]` pings the admins
- RSS: `/addrss` `/delrss` `/rss` posts new feed items every 5 minutes
- Languages: `/setlang en|ml|hi`
- Disable: `/disable` `/enable` `/disabled` per-chat command toggles
- Log channel: `/setlog` `/unsetlog`
- Misc: `/id` `/info` `/users` `/echo` `/ping`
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
