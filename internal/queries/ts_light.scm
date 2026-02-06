; TypeScript light queries (JS-compatible)
(import_statement) @import.def
(export_statement) @export.def
(function_declaration
  name: (identifier) @function.name
  parameters: (formal_parameters) @function.params
) @function.def
(class_declaration name: (identifier) @class.name) @class.def
(method_definition
  name: (property_identifier) @method.name
  parameters: (formal_parameters) @function.params
) @method.def
(call_expression function: (_) @call.name)
