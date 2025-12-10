; C# declarative queries

; Using and namespaces
(using_directive name: (_) @using.name) @using.def
(namespace_declaration name: (_) @namespace.name) @namespace.def
(file_scoped_namespace_declaration name: (_) @namespace.name) @namespace.def

; Types
(class_declaration name: (identifier) @class.name) @class.def
(interface_declaration name: (identifier) @interface.name) @interface.def
(struct_declaration name: (identifier) @struct.name) @struct.def
(enum_declaration name: (identifier) @enum.name) @enum.def

; Methods
((method_declaration
   name: (identifier) @method.name
   parameters: (parameter_list
     (parameter name: (identifier) @param.name)*
   )?
) @method.def)

; Constructors
((constructor_declaration
   name: (identifier) @constructor.name
   parameters: (parameter_list
     (parameter name: (identifier) @param.name)*
   )?
) @constructor.def)

; Fields and properties
((field_declaration 
   (variable_declaration (variable_declarator name: (identifier) @field.name))
) @field.def)

((property_declaration 
   name: (identifier) @property.name
) @property.def)

; Calls
(invocation_expression function: (member_access_expression name: (identifier) @call.name))
(invocation_expression function: (identifier) @call.name)
(object_creation_expression type: (identifier) @call.name)
