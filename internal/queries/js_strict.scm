(import_statement (import_clause) @import.clause (string) @import.path) @import.def
(export_statement) @export.def

((function_declaration
   name: (identifier) @function.name
   parameters: (formal_parameters) @function.params
) @function.def)

((generator_function
   name: (identifier) @function.name
   parameters: (formal_parameters) @function.params
) @function.def)

((function_expression
   name: (identifier)? @function.name
   parameters: (formal_parameters) @function.params
) @function.def)

((arrow_function
   parameters: (_) @function.params
) @function.def)

((class_declaration
   name: (identifier) @class.name
) @class.def)

((method_definition
   name: (property_identifier) @method.name
   parameters: (formal_parameters) @function.params
) @method.def)

(call_expression
  function: (_) @call.name
) @call.expression

(new_expression
  constructor: (_) @call.name
) @call.expression
