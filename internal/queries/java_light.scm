; Java light queries (compatible)
(method_invocation name: (identifier) @call.name)
(object_creation_expression type: (type_identifier) @call.name)
(object_creation_expression) @call.expression
(class_declaration name: (identifier) @class.name) @class.def
(interface_declaration name: (identifier) @interface.name) @interface.def
(enum_declaration name: (identifier) @enum.name) @enum.def
(method_declaration name: (identifier) @method.name) @method.def
(constructor_declaration name: (identifier) @constructor.name) @constructor.def
(field_declaration) @field.def
(local_variable_declaration) @local.def
(package_declaration) @package.def
(import_declaration) @import.def
