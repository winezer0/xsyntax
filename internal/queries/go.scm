; Go declarative queries

; Imports
(import_spec path: (interpreted_string_literal) @import.path) @import.def

; Functions
((function_declaration
   name: (identifier) @function.name
   parameters: (parameter_list
     (parameter_declaration name: (identifier) @param.name type: (_) @param.type)*
   )?
) @function.def)

; Methods
((method_declaration
   name: (field_identifier) @method.name
   parameters: (parameter_list
     (parameter_declaration name: (identifier) @param.name type: (_) @param.type)*
   )?
) @method.def)

; Structs
((type_declaration (type_spec name: (type_identifier) @struct.name type: (struct_type) @struct.type)) @struct.def)

; Vars and consts
(var_declaration (var_spec name: (identifier) @var.name type: (_) @var.type) ) @var.def
(const_declaration (const_spec name: (identifier) @const.name type: (_) @const.type)? ) @const.def

; Calls
(call_expression function: (_) @call.name)
