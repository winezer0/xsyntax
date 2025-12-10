; Java declarative queries

; Packages and imports
(package_declaration) @package.def
(import_declaration) @import.def

; Types
(class_declaration name: (identifier) @class.name) @class.def
(interface_declaration name: (identifier) @interface.name) @interface.def
(enum_declaration name: (identifier) @enum.name) @enum.def

; Methods
((method_declaration
   name: (identifier) @method.name
   parameters: (formal_parameters
     (formal_parameter name: (identifier) @param.name)*
   )?
) @method.def)

; Constructors
((constructor_declaration
   name: (identifier) @constructor.name
   parameters: (formal_parameters
     (formal_parameter name: (identifier) @param.name)*
   )?
) @constructor.def)

; Fields and locals
(field_declaration) @field.def
(local_variable_declaration) @local.def

; Calls
(method_invocation name: (identifier) @call.name)
(object_creation_expression type: (type_identifier) @call.name)
