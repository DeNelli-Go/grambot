# grambot

A group management bot for Telegram, in the spirit of the classic tgbot -
but built fully in Go on [go-gram](https://github.com/shamilhabeebnelli/go-gram),
our own MTProto client. No Bot API server: the bot talks MTProto directly.

## Features

Clara (@goclarabot) follows the Rose group management bot command by command:
reply texts, keyboards and settings screens are matched against live captures.

- Moderation: `/ban` `/unban` `/kick` `/kickme`, `/mute` `/unmute`, timed `/tban` `/tmute`, `/purge` family, `/del`
- Warnings: `/warn` `/dwarn` `/swarn` `/warns` `/resetwarns` `/rmwarn`, `/warnlimit` `/warnmode` `/warntime`
- Admins: `/promote` `/demote` `/adminlist` `/admincache`, anonymous admin and admin error toggles
- Blocklist and allowlist: modes, delete toggle, per-word actions
- Filters and notes: `/filter` `/stop` `/save` `/get` `#tag`, private notes, saved list
- Locks: all 52 Rose lock types are accepted, with enforcement for every type the message data exposes (`/locktypes` lists them), `/lockwarns`, `/allowlist`
- Antiflood and antiraid: `/setflood` `/floodmode` `/clearflood`, `/antiraid` `/raidtime` `/raidactiontime` `/autoantiraid`
- Greetings: `/welcome` `/goodbye` `/welcomemute` `/cleanwelcome` `/cleanservice`, captchas (button, math, text)
- Rules: `/rules` `/setrules` `/privaterules` `/rulesbutton`
- Federations: create, join, ban, import and export, subscriptions, promote and demote
- Pins: `/pin` `/permapin` `/unpin` `/unpinall` `/antichannelpin` `/cleanlinked`
- Log channel: `/setlog` `/unsetlog` `/logcategories` with entries for settings and admin actions
- Chat data: `/export` and `/import` (reply to an export file), `/clearall`, `/reset`
- Topics (forums), `/disable` `/enable`, `/cleancommand`, connections, languages, reports, approvals, AFK, RSS
- Misc: `/id` `/info` `/runs` `/limits` `/markdownhelp`
- Owner override: ids in `GRAMBOT_OWNERS` count as admins everywhere

## Known gaps

- Lock types Telegram does not expose on an ordinary message are accepted but never match:
  bot, collage, comment, forwardbot, guestbot, outsidereaction, reaction, richmessage,
  slideshow, stickerpremium, widget.
- Some status and success texts could not be captured from Rose and are guesses. They are
  marked `NOT CAPTURED` in the source.
- Inline mode is not in go-gram yet.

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
- `internal/store` - the database: a JSON file by default, or Postgres (Neon) when `GRAMBOT_DATABASE_URL` is set. On the first start with an empty database it imports the JSON file (and its media) once and leaves the file untouched as a backup. The Postgres client is our own, with TLS and SCRAM-SHA-256, no driver dependency

go-gram is vendored under `vendor/`, so the build needs no network access.

## License

GPL-3.0 (see COPYING) with LGPL-3.0 (see COPYING.lesser), Copyright Shamil Habeeb Nelli.

Made by Nelli.
