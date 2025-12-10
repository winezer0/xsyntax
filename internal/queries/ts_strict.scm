; TypeScript strict queries (will fallback to light if grammar unsupported)
(import_statement (import_clause) @import.clause (string) @import.path) @import.def
(export_statement) @export.def

((function_declaration
   name: (identifier) @function.name
   parameters: (formal_parameters (identifier) @param.name*)
   return_type: (type_annotation) @method.return_type
) @function.def)

((class_declaration
   name: (identifier) @class.name
) @class.def)

((method_definition
   name: (property_identifier) @method.name
   parameters: (formal_parameters (identifier) @param.name*)
   return_type: (type_annotation) @method.return_type
) @method.def)

(call_expression function: (_) @call.name)
