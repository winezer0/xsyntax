; C# light queries (compatible)
(invocation_expression function: (member_access_expression name: (identifier) @call.name))
(invocation_expression function: (identifier) @call.name)
(object_creation_expression type: (identifier) @call.name)
(using_directive name: (_) @using.name) @using.def
(namespace_declaration name: (_) @namespace.name) @namespace.def
(file_scoped_namespace_declaration name: (_) @namespace.name) @namespace.def
(class_declaration name: (identifier) @class.name) @class.def
(interface_declaration name: (identifier) @interface.name) @interface.def
(struct_declaration name: (identifier) @struct.name) @struct.def
(enum_declaration name: (identifier) @enum.name) @enum.def
(method_declaration name: (identifier) @method.name) @method.def
(constructor_declaration name: (identifier) @constructor.name) @constructor.def
(field_declaration (variable_declaration (variable_declarator name: (identifier) @field.name))) @field.def
(property_declaration name: (identifier) @property.name) @property.def
