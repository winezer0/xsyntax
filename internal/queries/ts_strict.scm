; TypeScript strict queries (will fallback to light if grammar unsupported)
(import_statement (import_clause) @import.clause (string) @import.path) @import.def
(export_statement) @export.def

((function_declaration
   name: (identifier) @function.name
   parameters: (formal_parameters
        [
            (required_parameter pattern: (identifier) @param.name)
            (optional_parameter pattern: (identifier) @param.name)
            (identifier) @param.name
        ]*
   ) @function.params
   return_type: (_)? @method.return_type
) @function.def)

((class_declaration
   name: (_) @class.name
) @class.def)

((interface_declaration
   name: (_) @class.name
) @interface.def)

((enum_declaration
   name: (_) @class.name
) @enum.def)

((method_definition
   name: (_) @method.name
   parameters: (formal_parameters
        [
            (required_parameter pattern: (identifier) @param.name)
            (optional_parameter pattern: (identifier) @param.name)
            (identifier) @param.name
        ]*
   ) @function.params
   return_type: (_)? @method.return_type
) @method.def)

(call_expression function: (_) @call.name)
