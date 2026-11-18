# frozen_string_literal: true

require 'test_helper'

class SchemasTest < Minitest::Test
  Blolol::ChatEvents::SCHEMAS_PATH.glob('**/*.json').sort.each do |path|
    name = path.relative_path_from(Blolol::ChatEvents::SCHEMAS_PATH).to_s

    define_method("test_#{name}_is_a_valid_2020_12_schema") do
      schema = JSON.parse(path.read)

      assert_equal 'https://json-schema.org/draft/2020-12/schema', schema['$schema']
      assert JSONSchemer.valid_schema?(schema), JSONSchemer.validate_schema(schema).map { it['error'] }.join("\n")
    end
  end
end
