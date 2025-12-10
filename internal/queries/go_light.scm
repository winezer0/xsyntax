; Go light queries (compatible)
(call_expression function: (_) @call.name)
(function_declaration name: (identifier) @function.name) @function.def
(method_declaration name: (field_identifier) @method.name) @method.def
(type_declaration (type_spec name: (type_identifier) @struct.name type: (struct_type))) @struct.def
(var_declaration) @var.def
(const_declaration) @const.def
(import_spec path: (interpreted_string_literal) @import.path) @import.def
