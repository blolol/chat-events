# Blolol Chat Event Schemas

This repository is the source of truth for events published on Blolol's chat bridge event stream.

- [`schemas/`](schemas): JSON Schema files for event types.
- [`fixtures/`](fixtures): Example events. CI checks that every file in `fixtures/valid` passes and every file in `fixtures/invalid` fails.
- A Ruby gem, `blolol-chat_events`, which includes the schemas and a validator.
- Go types, generated from the schemas, in [`chatevents/`](chatevents).

## Events

Every event has `version`, `type`, `timestamp` and `server`. There are two archetypes:

- **Chat events** are what chat platform relays post to chat. They also require `channel`, `user` and `content`, the plain text of the event. They may include `gateway`, `formatted` spans, platform `representations` and, when Wheaties sent them, `invocation`.
- **Control events** coordinate services, and never have `content`, so a relay can't post one to chat by mistake.

| Type | Kind | Schema |
| --- | --- | --- |
| `message` | chat | [`events/message.json`](schemas/events/message.json): attachments, replies (with the replied-to message's stream entry, when the relay knows it), `as_reply` for messages meant as replies to `in_reply_to`, and the platform's message ID |
| `join` | chat | [`events/join.json`](schemas/events/join.json) |
| `leave` | chat | [`events/leave.json`](schemas/events/leave.json): IRC parts, quits and kicks, and their equivalents on other platforms, with a `reason` |
| `nick` | chat | [`events/nick.json`](schemas/events/nick.json): `user.name` is the new nick, `nick.previous` the old one |
| `topic` | chat | [`events/topic.json`](schemas/events/topic.json) |
| `edit` | control | [`events/edit.json`](schemas/events/edit.json): a user edited a message. The new text is in `edited`, not `content`, so it's never posted as text. Relays edit their copies of the `target`, and the chat log archive shows the newest text |
| `delete` | control | [`events/delete.json`](schemas/events/delete.json): a message was deleted. Relays delete their copies of the `target`, and the chat log archive deletes it |
| `reaction` | control | [`events/reaction.json`](schemas/events/reaction.json): a user added or removed a reaction. Relays react to their copies of the `target` |
| `minecraft:advancement` | chat | [`events/minecraft-advancement.json`](schemas/events/minecraft-advancement.json) |
| `minecraft:death` | chat | [`events/minecraft-death.json`](schemas/events/minecraft-death.json): the game's death message, and the killer when it was a player |
| `minecraft:server:started`, `minecraft:server:stopping`, `minecraft:server:stopped` | chat | [`events/minecraft-server.json`](schemas/events/minecraft-server.json): a Minecraft server's lifecycle. The server caused them, so `user` is named, such as `Minecraft`, without a `uuid`. A server only sends the stopping and stopped events when it shuts down cleanly |
| `wheaties:invocation` | control | [`events/wheaties-invocation.json`](schemas/events/wheaties-invocation.json): an invocation's lifecycle, which relays use for a typing indicator |
| `bridge:gateways:update` | control | [`events/bridge-gateways-update.json`](schemas/events/bridge-gateways-update.json): a new chat gateway config snapshot ([`gateways.json`](schemas/gateways.json)): each gateway's channels, whether it's `archive`d, and the chat event types it `mirror`s |

Core types, which more than one platform emits, aren't namespaced. Types that one platform or service owns are namespaced by it.

**Edits, deletes and reactions** name their `target` by the platform's message ID, and by its stream entry when the relay still knows it ([`defs.json`](schemas/defs.json)'s `message_target`). Edits and deletes are only about messages users sent: deleting a relay's copy of a message on one platform affects only that platform. A reaction can be to a relay's copy, and its `entry_id` is then the entry of the message copied, so the reaction reaches the original and every other copy. They're control events, so they never need `content`, and gateways' `mirror` doesn't list them: a relay acts on one whenever it has a copy of the target.

**Validate against [`schemas/event.json`](schemas/event.json).** It picks the schema for the event's `type`, then applies the rules for its platform:

- [`platforms/irc.json`](schemas/platforms/irc.json), [`platforms/discord.json`](schemas/platforms/discord.json) and [`platforms/minecraft.json`](schemas/platforms/minecraft.json) apply to events whose `server.platform` is that platform. They require the IDs that identify things there: `server.id`, `channel.id` and `user.id` on Discord, `user.uuid` on Minecraft, except on `minecraft:server:*` events, and `channel.name` on IRC. On IRC, `user.authname` is set when the user is logged in.
- **Minecraft has several servers**, unlike IRC and Discord. Each Minecraft server sets `server.id` to its own slug, such as `perkpack-4`, and gateways name a Minecraft channel's `server` by that slug. A Minecraft relay posts events from every other server, including other Minecraft servers, and skips only its own server's events.
- An event from a service (`wheaties`, `relay` or `bridge`) says where it should go instead of where it happened: either a `gateway`, or a `channel` with a `platform`, which then follows that platform's rules for identifying channels.
- Each platform schema also defines that platform's `representation`. Discord's encodes its message limits: 2,000 characters of `content`, 10 embeds, a 256-character title, a 4,096-character description and 25 fields with 1,024-character values. JSON Schema can't express Discord's limit of 6,000 characters across all of a message's embeds, so the Ruby validator checks it in code.

The shared pieces are [`envelope.json`](schemas/envelope.json), [`chat-event.json`](schemas/chat-event.json), [`control-event.json`](schemas/control-event.json), [`server.json`](schemas/server.json), [`channel.json`](schemas/channel.json), [`user.json`](schemas/user.json), [`gateway.json`](schemas/gateway.json), [`formatted.json`](schemas/formatted.json), [`representations.json`](schemas/representations.json) and [`defs.json`](schemas/defs.json).

Objects allow properties the schemas don't list, so a platform can embed extra detail. Representations pass through whatever the platform accepts, such as any field of a Discord webhook payload.

### Redis stream entry fields

Producers write each event with `XADD chat:events *`. Besides `payload`, which holds the full event JSON, the entry has fields copied from the event, so consumers can filter without parsing `payload`:

| Field | When |
| --- | --- |
| `type` | always |
| `server.platform` | always |
| `server.name` | always |
| `timestamp` | always |
| `channel.name` | when the event has a channel name |
| `gateway.id` | when the event has a gateway |
| `invocation.id` | when the event has an invocation |
| `in_reply_to` | when the event has `in_reply_to` |
| `payload` | always |

## Versioning

`version` is one integer on every event. It gets bumped for breaking changes.

- **Doesn't change the version:** adding an optional field, a new event type, a new platform or a new value where consumers already tolerate unknown ones.
- **Changes the version:** removing or renaming a field, changing a field's type or meaning, or making a field required.

For a version change, consumers learn to read both versions and deploy first. Then producers switch.

**Producers validate, consumers tolerate.** Producers validate the events they publish. Consumers should ignore fields and event types they don't know.

The Ruby gem's version (`Blolol::ChatEvents::VERSION`) follows semantic versioning, separately from the schema version.

## Ruby

```ruby
# Gemfile
gem 'blolol-chat_events', github: 'blolol/chat-events'
```

```ruby
require 'blolol/chat_events'

Blolol::ChatEvents.validate(event)   # => [] or a list of error messages
Blolol::ChatEvents.valid?(event)     # => true or false
Blolol::ChatEvents.validate!(event)  # => event, or raises Blolol::ChatEvents::InvalidEvent

# Check one platform's representation on its own, such as a webhook payload a command built
Blolol::ChatEvents.validate_representation(:discord, { content: 'Liftoff!' })

# Any schema in schemas/, as a JSONSchemer::Schema
Blolol::ChatEvents.schema('gateways').valid?(snapshot)
```

`event` can be a Hash, with string or symbol keys, or a JSON string. Validation uses [`json_schemer`](https://github.com/davishmcclurken/json_schemer).

## Go

```go
import "github.com/blolol/chat-events/chatevents"

eventType, err := chatevents.PeekType(payload)

switch eventType {
case "message":
	message, err := chatevents.UnmarshalMessage(payload)
	// ...
default:
	// Consumers ignore event types they don't know
}
```

Each event type has its own struct, such as `Message`, `Join` and `WheatiesInvocation`, generated from its schema in `schemas/events/` with [quicktype](https://quicktype.io) into [`chatevents/types.go`](chatevents/types.go). Don't edit that file by hand. After changing a schema, regenerate it with `bin/generate-go`, which needs Node and Go, and commit the result. CI fails when it's out of date. The Go tests decode every valid fixture into its type and check that encoding it again loses nothing.

The Go types don't validate. quicktype ignores the `if`/`then` rules that `event.json` adds, such as each platform's required IDs. Relays are consumers, so they tolerate what they don't know. `Representations` is a map of raw JSON, so a relay can pass its platform's payload through, such as a Discord webhook payload, without losing fields the schemas don't list. A value of `false` means skip the event.

## Development

```sh
bundle install
bundle exec rake test   # Schemas against the meta-schema, fixtures against the schemas, the gem

bin/generate-go         # Regenerate chatevents/ from the schemas
go test ./...           # Fixtures against the Go types
```

To change the schema:

1. Edit the schema files, and decide whether the change is breaking (see [Versioning](#versioning)).
2. Add or update fixtures: a valid example and, for a new rule, an invalid one.
3. Regenerate the Go types and run both test suites.
