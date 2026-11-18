# frozen_string_literal: true

require 'json'
require 'json_schemer'
require 'pathname'
require_relative 'chat_events/version'

module Blolol
  # The JSON Schemas for events on the chat:events stream, and a validator for them.
  #
  #   Blolol::ChatEvents.validate(event)   # => [] or a list of error messages
  #   Blolol::ChatEvents.valid?(event)     # => true or false
  #   Blolol::ChatEvents.validate!(event)  # raises InvalidEvent
  #
  # Producers validate the events they publish. Consumers should tolerate fields and event types
  # they don't know, so they don't need this in production.
  module ChatEvents
    # The value of `version` in every event. Only breaking changes bump it (see the README).
    SCHEMA_VERSION = 1

    SCHEMAS_PATH = Pathname.new(__dir__).join('../../schemas').expand_path

    # Discord allows 6,000 characters across all of a message's embeds. JSON Schema can't express a
    # sum, so the schemas leave it out and the validator checks it here.
    DISCORD_EMBEDS_MAX_CHARACTERS = 6000

    class InvalidEvent < StandardError
      attr_reader :errors

      def initialize(errors)
        @errors = errors
        super("Invalid chat event: #{errors.join('; ')}")
      end
    end

    @schemas = {}
    @schemas_mutex = Mutex.new

    class << self
      # Returns error messages for an event, as a Hash or a JSON string, or an empty Array when the
      # event is valid.
      def validate(event)
        event = normalize(event)
        errors = errors_for(schema('event'), event)
        errors + discord_embed_errors(event.dig('representations', 'discord'), '/representations/discord')
      rescue JSON::ParserError => e
        ["Event isn't valid JSON: #{e.message}"]
      end

      def valid?(event)
        validate(event).empty?
      end

      # Returns the event when it's valid, or raises InvalidEvent.
      def validate!(event)
        errors = validate(event)
        raise InvalidEvent, errors unless errors.empty?

        event
      end

      # Checks one platform's representation on its own, such as a Discord webhook payload a
      # command built, against that platform's schema and limits.
      def validate_representation(platform, representation)
        platform = platform.to_s
        representations = normalize(platform => representation)
        errors = errors_for(schema('representations'), representations)
        errors += discord_embed_errors(representations['discord'], '/discord') if platform == 'discord'
        errors
      end

      # Returns the JSONSchemer schema for a file in schemas/, such as 'event' or 'gateways'.
      def schema(name)
        @schemas_mutex.synchronize do
          @schemas[name] ||= JSONSchemer.schema(SCHEMAS_PATH.join("#{name}.json"))
        end
      end

      private

      # Symbol keys, Times and the like become what they'd look like on the stream.
      def normalize(event)
        event.is_a?(String) ? JSON.parse(event) : JSON.parse(JSON.generate(event))
      end

      def errors_for(schemer, data)
        schemer.validate(data).map { |error| error.fetch('error') }.uniq
      end

      def discord_embed_errors(representation, pointer)
        return [] unless representation.is_a?(Hash) && representation['embeds'].is_a?(Array)

        total = representation['embeds'].sum { |embed| discord_embed_characters(embed) }
        return [] if total <= DISCORD_EMBEDS_MAX_CHARACTERS

        ["value at `#{pointer}/embeds` has #{total} characters across its embeds, more than " \
         "Discord's limit of #{DISCORD_EMBEDS_MAX_CHARACTERS}"]
      end

      def discord_embed_characters(embed)
        return 0 unless embed.is_a?(Hash)

        fields = Array(embed['fields']).grep(Hash).flat_map { |field| [field['name'], field['value']] }
        texts = [embed['title'], embed['description'], embed.dig('footer', 'text'),
                 embed.dig('author', 'name'), *fields]
        texts.grep(String).sum(&:length)
      end
    end
  end
end
