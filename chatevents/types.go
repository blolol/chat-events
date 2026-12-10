// Code generated from JSON Schema using quicktype. DO NOT EDIT.
// To parse and unparse this JSON data, add this code to your project and do:
//
//    bridgeGatewaysUpdate, err := UnmarshalBridgeGatewaysUpdate(bytes)
//    bytes, err = bridgeGatewaysUpdate.Marshal()
//
//    delete, err := UnmarshalDelete(bytes)
//    bytes, err = delete.Marshal()
//
//    edit, err := UnmarshalEdit(bytes)
//    bytes, err = edit.Marshal()
//
//    join, err := UnmarshalJoin(bytes)
//    bytes, err = join.Marshal()
//
//    leave, err := UnmarshalLeave(bytes)
//    bytes, err = leave.Marshal()
//
//    message, err := UnmarshalMessage(bytes)
//    bytes, err = message.Marshal()
//
//    minecraftAdvancement, err := UnmarshalMinecraftAdvancement(bytes)
//    bytes, err = minecraftAdvancement.Marshal()
//
//    minecraftDeath, err := UnmarshalMinecraftDeath(bytes)
//    bytes, err = minecraftDeath.Marshal()
//
//    minecraftServer, err := UnmarshalMinecraftServer(bytes)
//    bytes, err = minecraftServer.Marshal()
//
//    nick, err := UnmarshalNick(bytes)
//    bytes, err = nick.Marshal()
//
//    reaction, err := UnmarshalReaction(bytes)
//    bytes, err = reaction.Marshal()
//
//    topic, err := UnmarshalTopic(bytes)
//    bytes, err = topic.Marshal()
//
//    wheatiesInvocation, err := UnmarshalWheatiesInvocation(bytes)
//    bytes, err = wheatiesInvocation.Marshal()

package chatevents

import "time"

import "encoding/json"

func UnmarshalBridgeGatewaysUpdate(data []byte) (BridgeGatewaysUpdate, error) {
	var r BridgeGatewaysUpdate
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *BridgeGatewaysUpdate) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalDelete(data []byte) (Delete, error) {
	var r Delete
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Delete) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalEdit(data []byte) (Edit, error) {
	var r Edit
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Edit) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalJoin(data []byte) (Join, error) {
	var r Join
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Join) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalLeave(data []byte) (Leave, error) {
	var r Leave
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Leave) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalMessage(data []byte) (Message, error) {
	var r Message
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Message) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalMinecraftAdvancement(data []byte) (MinecraftAdvancement, error) {
	var r MinecraftAdvancement
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *MinecraftAdvancement) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalMinecraftDeath(data []byte) (MinecraftDeath, error) {
	var r MinecraftDeath
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *MinecraftDeath) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalMinecraftServer(data []byte) (MinecraftServer, error) {
	var r MinecraftServer
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *MinecraftServer) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalNick(data []byte) (Nick, error) {
	var r Nick
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Nick) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalReaction(data []byte) (Reaction, error) {
	var r Reaction
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Reaction) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalTopic(data []byte) (Topic, error) {
	var r Topic
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Topic) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalWheatiesInvocation(data []byte) (WheatiesInvocation, error) {
	var r WheatiesInvocation
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *WheatiesInvocation) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

// Rails changed a gateway. It writes the same snapshot to the bridge:gateways key in the
// same transaction.
//
// An event that coordinates services instead of carrying chat. It never has content, so a
// relay that falls back to content can't post it.
//
// The fields every event has, chat or control.
type BridgeGatewaysUpdate struct {
	Gateways GatewaySnapshot `json:"gateways"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type BridgeGatewaysUpdateType `json:"type"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// Every gateway, as Rails publishes it to the bridge:gateways key and in
// bridge:gateways:update events. A platform channel belongs to at most one gateway.
type GatewaySnapshot struct {
	Gateways []Gateway `json:"gateways"`
	// Increases with every change. Relays ignore a snapshot that isn't newer than the one they
	// have.
	Version int64 `json:"version"`
}

type Gateway struct {
	// Whether the chat log archiver keeps this gateway's chat events. It's off until the people
	// in the room agree. Absent means false.
	Archive  *bool            `json:"archive,omitempty"`
	Channels []GatewayChannel `json:"channels"`
	ID       string           `json:"id"`
	// The chat event types that relays post to the gateway's other platforms. Absent means only
	// message.
	Mirror []ChatEventType `json:"mirror,omitempty"`
	Name   string          `json:"name"`
}

// A platform channel, identified the way its platform identifies channels: by name on IRC
// and Minecraft, by ID on Discord.
type GatewayChannel struct {
	ID       *string      `json:"id,omitempty"`
	Name     *string      `json:"name,omitempty"`
	Platform ChatPlatform `json:"platform"`
	// The server: its name on IRC, the guild ID on Discord, and its slug (server.id) on
	// Minecraft.
	Server string `json:"server"`
}

// The platform and server an event came from. Services name their instance, such as a pod.
type Server struct {
	// Minecraft: the address players connect to.
	Address *string `json:"address,omitempty"`
	// Discord: the guild ID. Minecraft: the server's configured slug, unique among Blolol's
	// Minecraft servers, since there are several. Gateways identify a Minecraft server by it.
	ID *string `json:"id,omitempty"`
	// A descriptive server name, such as irc.blolol.com, or a service's instance name. Also a
	// stream entry field.
	Name     string   `json:"name"`
	Platform Platform `json:"platform"`
	// Minecraft: the game version.
	Version *string `json:"version,omitempty"`
}

// A message was deleted. Relays delete their copies of it, where their platform allows,
// finding them by target.entry_id. The chat log archive deletes it too.
//
// An event that coordinates services instead of carrying chat. It never has content, so a
// relay that falls back to content can't post it.
//
// The fields every event has, chat or control.
type Delete struct {
	Channel Channel           `json:"channel"`
	Gateway *GatewayReference `json:"gateway,omitempty"`
	// Why it was deleted, when the platform says, such as REDACT's reason.
	Reason *string       `json:"reason,omitempty"`
	Target MessageTarget `json:"target"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type DeleteType `json:"type"`
	// Who deleted the message, when the platform says, such as whoever sent an IRC REDACT.
	// Discord doesn't say.
	User *User `json:"user,omitempty"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// On an event from a chat platform, where it happened. On a chat event from a service,
// where it should go, unless it has a gateway. Platforms identify channels their own way:
// IRC and Minecraft by name, Discord by ID.
type Channel struct {
	// Discord: the channel ID.
	ID *string `json:"id,omitempty"`
	// The channel name as the platform shows it, such as #perkele. On IRC, a DM's name is the
	// other user's nick.
	Name *string `json:"name,omitempty"`
	// On a chat event from a service with no gateway: the one platform whose relay posts it.
	Platform *ChatPlatform `json:"platform,omitempty"`
	// On a chat event from a service with no gateway, for a platform with several servers: the
	// one server whose relay posts it. Minecraft: the server's slug (server.id).
	Server *string `json:"server,omitempty"`
	// Whether the channel is shared or a direct message. DMs never belong to a gateway and are
	// never archived.
	Type *ChannelType `json:"type,omitempty"`
}

// The gateway a chat event belongs to. When an event has one, relays route by it and ignore
// channel. gateway.id is also a stream entry field.
type GatewayReference struct {
	ID string `json:"id"`
}

// The message an edit, delete or reaction is about, on the platform the event came from.
// Edits and deletes are about a message a user sent there. A reaction can also be to a
// relay's copy of another platform's message, and its entry_id is then that message's entry.
type MessageTarget struct {
	// The stream entry for the message, when the relay's message ID map still has it (for 7
	// days, as long as the stream keeps entries): the entry the relay emitted for it or, for a
	// reaction to a copy, the entry it posted the copy of. Relays find their own copy of the
	// message, or the original, by it. Without it, consumers can only match message_id, such as
	// against the chat log archive.
	EntryID *string `json:"entry_id,omitempty"`
	// The platform's ID for the message, such as a Discord message ID or an IRC msgid.
	MessageID string `json:"message_id"`
}

// Who deleted the message, when the platform says, such as whoever sent an IRC REDACT.
// Discord doesn't say.
//
// Who caused an event, identified only by platform identity. Relays never resolve it to a
// Blolol.com user; the dispatcher does.
//
// Who edited the message, which is who sent it.
//
// Who kicked or banned the user, when the platform says.
//
// Who sent the message being replied to, when the platform says.
//
// The player who killed them, when it was a player.
//
// Who reacted.
type User struct {
	// IRC: the account the user is logged in to, which is their Blolol.com username. Absent
	// when they aren't logged in.
	Authname *string `json:"authname,omitempty"`
	// IRC: the user's host.
	Host *string `json:"host,omitempty"`
	// Discord: the user ID.
	ID *string `json:"id,omitempty"`
	// The user's name or nick as the platform shows it.
	Name string `json:"name"`
	// IRC: the user's real name.
	Realname *string `json:"realname,omitempty"`
	// IRC: the user's ident.
	User *string `json:"user,omitempty"`
	// Minecraft: the player's UUID.
	UUID *string `json:"uuid,omitempty"`
}

// A user edited a message they sent. Relays edit their copies of it, where their platform
// allows, finding them by target.entry_id. It's a control event, with the new text in
// edited rather than content, so a relay that doesn't know it never posts it. The chat log
// archive keeps it, and shows the message's newest text.
//
// An event that coordinates services instead of carrying chat. It never has content, so a
// relay that falls back to content can't post it.
//
// The fields every event has, chat or control.
type Edit struct {
	Channel Channel `json:"channel"`
	// The message as it is now.
	Edited  EditedMessage     `json:"edited"`
	Gateway *GatewayReference `json:"gateway,omitempty"`
	Target  MessageTarget     `json:"target"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type EditType `json:"type"`
	// Who edited the message, which is who sent it.
	User User `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// The message as it is now.
type EditedMessage struct {
	Attachments []Attachment `json:"attachments,omitempty"`
	// The new plain text, as in a message's content.
	Content   string `json:"content"`
	Formatted []Span `json:"formatted,omitempty"`
}

type Attachment struct {
	ContentType *string `json:"content_type,omitempty"`
	Filename    *string `json:"filename,omitempty"`
	// The file's size in bytes.
	Size *int64 `json:"size,omitempty"`
	URL  string `json:"url"`
}

// Spans of styled text that work on every platform. Each relay renders them its own way.
// The event's content is the same message as plain text.
type Span struct {
	Bold *bool `json:"bold,omitempty"`
	// One of IRC's 16 colors, in order from 0 to 15. Minecraft's named colors line up with
	// them. Discord drops colors.
	Color         *Color   `json:"color,omitempty"`
	Italic        *bool    `json:"italic,omitempty"`
	Mention       *Mention `json:"mention,omitempty"`
	Monospace     *bool    `json:"monospace,omitempty"`
	Strikethrough *bool    `json:"strikethrough,omitempty"`
	// The span's text. For a mention, how to show it on platforms that can't mention that
	// identity.
	Text      string `json:"text"`
	Underline *bool  `json:"underline,omitempty"`
}

// A platform identity the span mentions, such as a Discord user, which Discord renders as
// <@id>.
type Mention struct {
	ID       *string      `json:"id,omitempty"`
	Name     *string      `json:"name,omitempty"`
	Platform ChatPlatform `json:"platform"`
	UUID     *string      `json:"uuid,omitempty"`
}

// A user joined a channel: an IRC JOIN, a Discord member joining the server, or a Minecraft
// player logging in. Gateways don't mirror it by default.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type Join struct {
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    JoinType `json:"type"`
	Channel Channel  `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// On an event Wheaties sent while running a command: which invocation sent it.
type InvocationOutput struct {
	// The top-level invocation's record ID (a UUIDv7). Also a stream entry field.
	ID string `json:"id"`
	// Counts up across the whole top-level invocation, so consumers can detect a missing
	// message.
	Sequence int64 `json:"sequence"`
	// The commands that sent this message, outermost first.
	Stack []string `json:"stack,omitempty"`
}

// A user left a channel: an IRC PART, QUIT or KICK, a Discord member leaving, being kicked
// or banned, or a Minecraft player logging out. Gateways don't mirror it by default.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type Leave struct {
	Leave LeaveDetails `json:"leave"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    LeaveType `json:"type"`
	Channel Channel   `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type LeaveDetails struct {
	// Who kicked or banned the user, when the platform says.
	By *User `json:"by,omitempty"`
	// The part, quit or kick message, if there was one.
	Message *string `json:"message,omitempty"`
	// left: the user chose to leave the channel (IRC PART). quit: the user disconnected (IRC
	// QUIT, Minecraft logout). kicked and banned: someone removed them.
	Reason LeaveReason `json:"reason"`
}

// A chat message, from a user on a chat platform or from a service such as Wheaties.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type Message struct {
	// True when the sender meant this message as a reply to the event in in_reply_to, such as
	// Wheaties.reply: relays post it as a native reply where they can (on Discord, or with a
	// +reply tag on IRC), and with a "nick: " prefix on IRC. Absent when in_reply_to only
	// traces what triggered the message, such as Wheaties.say.
	AsReply *bool `json:"as_reply,omitempty"`
	// Files attached to the message. Their URLs are also in content, so platforms without
	// attachments still show them.
	Attachments []Attachment `json:"attachments,omitempty"`
	// The platform's ID for this message, such as a Discord message ID or an IRC msgid, when it
	// has one.
	MessageID *string `json:"message_id,omitempty"`
	// The message this one replies to, such as a Discord message reference or an IRC +reply
	// tag. message_id is the platform's own ID for it; entry_id, when the relay knows it, is
	// its stream entry, so relays on other platforms can reply to their copy of it.
	Reply *Reply `json:"reply,omitempty"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    MessageType `json:"type"`
	Channel Channel     `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// The message this one replies to, such as a Discord message reference or an IRC +reply
// tag. message_id is the platform's own ID for it; entry_id, when the relay knows it, is
// its stream entry, so relays on other platforms can reply to their copy of it.
type Reply struct {
	// Plain text of the message being replied to, when the platform includes it.
	Content *string `json:"content,omitempty"`
	// The stream entry for the message being replied to: the entry the relay emitted for it, or
	// the one it posted a copy of. Set when the relay's message ID map still has it.
	EntryID *string `json:"entry_id,omitempty"`
	// The platform's ID for the message being replied to.
	MessageID string `json:"message_id"`
	// Who sent the message being replied to, when the platform says.
	User *User `json:"user,omitempty"`
}

// A Minecraft player made an advancement.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type MinecraftAdvancement struct {
	Advancement Advancement `json:"advancement"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    MinecraftAdvancementType `json:"type"`
	Channel Channel                  `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type Advancement struct {
	Description *string `json:"description,omitempty"`
	// The advancement's ID, such as story/lava_bucket.
	ID   string `json:"id"`
	Name string `json:"name"`
}

// A Minecraft player died.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type MinecraftDeath struct {
	Death Death `json:"death"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    MinecraftDeathType `json:"type"`
	Channel Channel            `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type Death struct {
	// The player who killed them, when it was a player.
	Killer *User `json:"killer,omitempty"`
	// The game's death message, such as "Doolan was slain by Zombie".
	Message string `json:"message"`
}

// A Minecraft server started, began stopping or stopped. The server itself caused the
// event, not a player, so its user has a name, such as Minecraft, and no uuid. Servers only
// send minecraft:server:stopping and minecraft:server:stopped when they shut down cleanly,
// never when they crash or are killed.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type MinecraftServer struct {
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    MinecraftServerType `json:"type"`
	Channel Channel             `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

// A user changed their nick. user.name is the new nick. On IRC, a nick change isn't tied to
// a channel, so the relay emits one event for each channel it shares with the user.
// Gateways don't mirror it by default.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type Nick struct {
	Nick NickChange `json:"nick"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    NickType `json:"type"`
	Channel Channel  `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type NickChange struct {
	// The user's nick before the change.
	Previous string `json:"previous"`
}

// A user added or removed a reaction to a message. Relays react to their copies of it,
// where their platform allows, finding them by target.entry_id.
//
// An event that coordinates services instead of carrying chat. It never has content, so a
// relay that falls back to content can't post it.
//
// The fields every event has, chat or control.
type Reaction struct {
	Channel  Channel           `json:"channel"`
	Gateway  *GatewayReference `json:"gateway,omitempty"`
	Reaction ReactionClass     `json:"reaction"`
	Target   MessageTarget     `json:"target"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type ReactionType `json:"type"`
	// Who reacted.
	User User `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type ReactionClass struct {
	Action ReactionAction `json:"action"`
	// A custom emoji's ID on its platform, such as a Discord emoji ID. Other platforms show its
	// name.
	CustomID *string `json:"custom_id,omitempty"`
	// The emoji: a Unicode emoji, or a custom emoji's name, such as one of a Discord server's
	// own.
	Emoji string `json:"emoji"`
}

// A user changed a channel's topic. user is who changed it. Gateways don't mirror it by
// default.
//
// An event that relays post to chat. Relays only post events that have content.
//
// The fields every event has, chat or control.
type Topic struct {
	Topic TopicChange `json:"topic"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type    TopicType `json:"type"`
	Channel Channel   `json:"channel"`
	// A human-readable plain text version of the event, for the archive, Wheaties.history and
	// platforms without a representation.
	Content   string            `json:"content"`
	Formatted []Span            `json:"formatted,omitempty"`
	Gateway   *GatewayReference `json:"gateway,omitempty"`
	// On an event Wheaties sent while running a command: which invocation sent it.
	Invocation      *InvocationOutput      `json:"invocation,omitempty"`
	Representations map[string]interface{} `json:"representations,omitempty"`
	User            User                   `json:"user"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type TopicChange struct {
	// The topic before the change, when the relay knows it.
	Previous *string `json:"previous,omitempty"`
	// The new topic. Empty when the topic was cleared.
	Text string `json:"text"`
}

// A command invocation's lifecycle. Relays use it only to show and clear a typing indicator
// in channel, and never post it.
//
// An event that coordinates services instead of carrying chat. It never has content, so a
// relay that falls back to content can't post it.
//
// The fields every event has, chat or control.
type WheatiesInvocation struct {
	Channel    Channel           `json:"channel"`
	Gateway    *GatewayReference `json:"gateway,omitempty"`
	Invocation InvocationStatus  `json:"invocation"`
	// The event type. Core types, which more than one platform emits, aren't namespaced. Types
	// that one platform or service owns are namespaced by it, such as minecraft:advancement.
	// Also a stream entry field.
	Type WheatiesInvocationType `json:"type"`
	// The stream entry ID of the event that triggered this one, such as the message that
	// invoked a command. Also a stream entry field.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	Server    Server  `json:"server"`
	// When the event occurred. Also a stream entry field.
	Timestamp time.Time `json:"timestamp"`
	// The schema version. It changes only for breaking changes; see the README.
	Version int64 `json:"version"`
}

type InvocationStatus struct {
	// The top-level command's name.
	Command string `json:"command"`
	// When the invocation has ended: how long it ran.
	DurationMS *int64 `json:"duration_ms,omitempty"`
	// Why a failed invocation failed. The error also goes to chat as a normal message.
	Error *InvocationError `json:"error,omitempty"`
	// The invocation record's ID (a UUIDv7). Also a stream entry field.
	ID string `json:"id"`
	// When the invocation has ended: how many messages it posted.
	Messages *int64          `json:"messages,omitempty"`
	Status   InvocationState `json:"status"`
}

// Why a failed invocation failed. The error also goes to chat as a normal message.
type InvocationError struct {
	Class   string `json:"class"`
	Message string `json:"message"`
}

// A chat platform, which has a relay that posts events to it.
//
// On a chat event from a service with no gateway: the one platform whose relay posts it.
type ChatPlatform string

const (
	ChatPlatformDiscord   ChatPlatform = "discord"
	ChatPlatformIRC       ChatPlatform = "irc"
	ChatPlatformMinecraft ChatPlatform = "minecraft"
)

// An event type that relays post to chat, as opposed to a control event type. Adding one
// doesn't change the schema version.
type ChatEventType string

const (
	ChatEventTypeJoin                    ChatEventType = "join"
	ChatEventTypeLeave                   ChatEventType = "leave"
	ChatEventTypeMessage                 ChatEventType = "message"
	ChatEventTypeMinecraftAdvancement    ChatEventType = "minecraft:advancement"
	ChatEventTypeMinecraftDeath          ChatEventType = "minecraft:death"
	ChatEventTypeMinecraftServerStarted  ChatEventType = "minecraft:server:started"
	ChatEventTypeMinecraftServerStopped  ChatEventType = "minecraft:server:stopped"
	ChatEventTypeMinecraftServerStopping ChatEventType = "minecraft:server:stopping"
	ChatEventTypeNick                    ChatEventType = "nick"
	ChatEventTypeTopic                   ChatEventType = "topic"
)

// Where an event came from: a chat platform, or a service that isn't one. Adding a platform
// doesn't change the schema version.
type Platform string

const (
	Bridge            Platform = "bridge"
	PlatformDiscord   Platform = "discord"
	PlatformIRC       Platform = "irc"
	PlatformMinecraft Platform = "minecraft"
	Relay             Platform = "relay"
	Wheaties          Platform = "wheaties"
)

type BridgeGatewaysUpdateType string

const (
	TypeBridgeGatewaysUpdate BridgeGatewaysUpdateType = "bridge:gateways:update"
)

// Whether the channel is shared or a direct message. DMs never belong to a gateway and are
// never archived.
type ChannelType string

const (
	ChannelTypeChannel ChannelType = "channel"
	Dm                 ChannelType = "dm"
)

type DeleteType string

const (
	TypeDelete DeleteType = "delete"
)

// One of IRC's 16 colors, in order from 0 to 15. Minecraft's named colors line up with
// them. Discord drops colors.
type Color string

const (
	Black      Color = "black"
	Blue       Color = "blue"
	Brown      Color = "brown"
	Cyan       Color = "cyan"
	Green      Color = "green"
	Grey       Color = "grey"
	LightBlue  Color = "light_blue"
	LightCyan  Color = "light_cyan"
	LightGreen Color = "light_green"
	LightGrey  Color = "light_grey"
	Magenta    Color = "magenta"
	Orange     Color = "orange"
	Pink       Color = "pink"
	Red        Color = "red"
	White      Color = "white"
	Yellow     Color = "yellow"
)

type EditType string

const (
	TypeEdit EditType = "edit"
)

type JoinType string

const (
	TypeJoin JoinType = "join"
)

// left: the user chose to leave the channel (IRC PART). quit: the user disconnected (IRC
// QUIT, Minecraft logout). kicked and banned: someone removed them.
type LeaveReason string

const (
	Banned LeaveReason = "banned"
	Kicked LeaveReason = "kicked"
	Left   LeaveReason = "left"
	Quit   LeaveReason = "quit"
)

type LeaveType string

const (
	TypeLeave LeaveType = "leave"
)

type MessageType string

const (
	TypeMessage MessageType = "message"
)

type MinecraftAdvancementType string

const (
	TypeMinecraftAdvancement MinecraftAdvancementType = "minecraft:advancement"
)

type MinecraftDeathType string

const (
	TypeMinecraftDeath MinecraftDeathType = "minecraft:death"
)

type MinecraftServerType string

const (
	TypeMinecraftServerStarted  MinecraftServerType = "minecraft:server:started"
	TypeMinecraftServerStopped  MinecraftServerType = "minecraft:server:stopped"
	TypeMinecraftServerStopping MinecraftServerType = "minecraft:server:stopping"
)

type NickType string

const (
	TypeNick NickType = "nick"
)

type ReactionAction string

const (
	Add    ReactionAction = "add"
	Remove ReactionAction = "remove"
)

type ReactionType string

const (
	TypeReaction ReactionType = "reaction"
)

type TopicType string

const (
	TypeTopic TopicType = "topic"
)

type InvocationState string

const (
	Failed   InvocationState = "failed"
	Finished InvocationState = "finished"
	Started  InvocationState = "started"
	TimedOut InvocationState = "timed_out"
)

type WheatiesInvocationType string

const (
	TypeWheatiesInvocation WheatiesInvocationType = "wheaties:invocation"
)
