; Python strict queries
(import_statement (dotted_name) @import.name) @import.def
(import_from_statement (dotted_name) @import.name) @import.def

((function_definition
   name: (identifier) @function.name
   parameters: (parameters) @function.params
   return_type: (_)? @method.return_type
) @function.def)

((class_definition
   name: (identifier) @class.name
) @class.def)

(call function: (identifier) @call.name)
(call function: (attribute) @call.name)
