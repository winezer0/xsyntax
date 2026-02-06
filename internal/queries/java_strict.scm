; Java strict queries (rich captures)
(package_declaration (_) @package.name) @package.def
(import_declaration (_) @import.name) @import.def

((class_declaration
   name: (identifier) @class.name
   superclass: (_)? @class.extends
   interfaces: (_)? @class.interfaces
) @class.def)

((interface_declaration
   name: (identifier) @interface.name
) @interface.def)

(enum_declaration name: (identifier) @enum.name) @enum.def

((method_declaration
   name: (identifier) @method.name
   parameters: (formal_parameters)
) @method.def)

((constructor_declaration
   name: (identifier) @constructor.name
   parameters: (formal_parameters)
) @constructor.def)

((field_declaration
   (variable_declarator name: (identifier) @field.name)
) @field.def)

((local_variable_declaration
   (variable_declarator name: (identifier) @local.name)
) @local.def)

(method_invocation name: (identifier) @call.name)
(object_creation_expression type: (type_identifier) @call.name)
(object_creation_expression) @call.expression
(explicit_constructor_invocation) @call.explicit
