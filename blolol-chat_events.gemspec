# frozen_string_literal: true

require_relative 'lib/blolol/chat_events/version'

Gem::Specification.new do |spec|
  spec.name = 'blolol-chat_events'
  spec.version = Blolol::ChatEvents::VERSION
  spec.authors = ['Ross Paffett']
  spec.email = ['ross@rosspaffett.com']

  spec.summary = 'JSON Schemas and a validator for events on the chat:events stream'
  spec.homepage = 'https://github.com/blolol/chat-events'
  spec.required_ruby_version = '>= 3.4'

  spec.files = Dir['lib/**/*.rb', 'schemas/**/*.json', 'README.md']
  spec.require_paths = %w(lib)

  spec.add_dependency 'json_schemer', '~> 2.5'
end
