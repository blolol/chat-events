# frozen_string_literal: true

require 'minitest/autorun'
require 'blolol/chat_events'

module FixtureHelpers
  FIXTURES_PATH = Pathname.new(__dir__).join('../fixtures').expand_path

  def self.paths(kind)
    FIXTURES_PATH.glob("#{kind}/*.json").sort
  end

  def fixture(kind, name)
    JSON.parse(FIXTURES_PATH.join(kind, "#{name}.json").read)
  end
end
