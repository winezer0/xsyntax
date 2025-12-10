; Java strict queries (rich captures)
(package_declaration name: (scoped_identifier) @package.name) @package.def
(import_declaration name: (scoped_identifier) @import.name) @import.def

((class_declaration
   name: (identifier) @class.name
   superclass: (type_identifier) @class.extends
   interfaces: (interface_type_list (type_identifier) @class.implements)
) @class.def)

((interface_declaration
   name: (identifier) @interface.name
   super_interfaces: (interface_type_list (type_identifier) @interface.extends)
) @interface.def)

(enum_declaration name: (identifier) @enum.name) @enum.def

((method_declaration
   name: (identifier) @method.name
   parameters: (formal_parameters
     (formal_parameter name: (identifier) @param.name type: (_) @param.type)*
   )?
) @method.def)

((constructor_declaration
   name: (identifier) @constructor.name
   parameters: (formal_parameters
     (formal_parameter name: (identifier) @param.name type: (_) @param.type)*
   )?
) @constructor.def)

((field_declaration
   (variable_declarator name: (identifier) @field.name)
   type: (_) @field.type
) @field.def)

((local_variable_declaration
   (variable_declarator name: (identifier) @local.name)
   type: (_) @local.type
) @local.def)

(method_invocation name: (identifier) @call.name)
(object_creation_expression type: (type_identifier) @call.name)
