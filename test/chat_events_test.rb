# frozen_string_literal: true

require 'test_helper'

class ChatEventsTest < Minitest::Test
  include FixtureHelpers

  def test_validate_accepts_hashes_with_symbol_keys
    event = JSON.parse(JSON.generate(fixture('valid', 'irc-message')), symbolize_names: true)

    assert_empty Blolol::ChatEvents.validate(event)
  end

  def test_validate_reports_where_an_event_is_invalid
    event = fixture('valid', 'discord-message')
    event['user'].delete('id')

    errors = Blolol::ChatEvents.validate(event)

    assert(errors.any? { it.include?('/user') && it.include?('id') }, errors.inspect)
  end

  def test_validate_reports_invalid_json
    errors = Blolol::ChatEvents.validate('{"version": 1,')

    assert_equal 1, errors.size
    assert_match(/isn't valid JSON/, errors.first)
  end

  def test_validate_bang_returns_a_valid_event
    event = fixture('valid', 'irc-message')

    assert_same event, Blolol::ChatEvents.validate!(event)
  end

  def test_validate_bang_raises_for_an_invalid_event
    error = assert_raises(Blolol::ChatEvents::InvalidEvent) do
      Blolol::ChatEvents.validate!(fixture('invalid', 'chat-event-without-content'))
    end

    refute_empty error.errors
  end

  def test_validate_checks_the_total_length_of_discord_embeds
    errors = Blolol::ChatEvents.validate(fixture('invalid', 'discord-embeds-total-too-long'))

    assert_equal 1, errors.size
    assert_match(/6002 characters across its embeds/, errors.first)
  end

  def test_validate_representation_checks_a_discord_payload
    payload = { content: 'x' * 2001 }

    refute_empty Blolol::ChatEvents.validate_representation(:discord, payload)
    assert_empty Blolol::ChatEvents.validate_representation(:discord, { content: 'Liftoff!' })
  end

  def test_validate_representation_checks_the_total_length_of_discord_embeds
    payload = { embeds: Array.new(2) { { description: 'x' * 3001 } } }

    errors = Blolol::ChatEvents.validate_representation('discord', payload)

    assert_equal 1, errors.size
  end

  def test_validate_representation_allows_false
    assert_empty Blolol::ChatEvents.validate_representation(:minecraft, false)
  end

  def test_gateway_snapshots_have_their_own_schema
    snapshot = fixture('valid', 'bridge-gateways-update')['gateways']

    assert Blolol::ChatEvents.schema('gateways').valid?(snapshot)
  end

  def test_schema_version_matches_the_envelope
    envelope = JSON.parse(Blolol::ChatEvents::SCHEMAS_PATH.join('envelope.json').read)

    assert_equal Blolol::ChatEvents::SCHEMA_VERSION, envelope.dig('properties', 'version', 'const')
  end
end
