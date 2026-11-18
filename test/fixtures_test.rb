# frozen_string_literal: true

require 'test_helper'

# Every fixture in fixtures/valid must pass, and every fixture in fixtures/invalid must fail.
class FixturesTest < Minitest::Test
  FixtureHelpers.paths('valid').each do |path|
    define_method("test_#{path.basename('.json')}_is_valid") do
      errors = Blolol::ChatEvents.validate(path.read)

      assert_empty errors, "#{path.basename} should be valid"
    end
  end

  FixtureHelpers.paths('invalid').each do |path|
    define_method("test_#{path.basename('.json')}_is_invalid") do
      refute Blolol::ChatEvents.valid?(path.read), "#{path.basename} should be invalid"
    end
  end
end
