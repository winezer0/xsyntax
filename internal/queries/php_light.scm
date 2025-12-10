; PHP light queries (compatible)
(function_definition name: (name) @function.name) @function.def
(method_declaration name: (name) @method.name) @method.def
(class_declaration name: (name) @class.name) @class.def
(interface_declaration name: (name) @interface.name) @interface.def
(trait_declaration name: (name) @trait.name) @trait.def
(scoped_call_expression) @call.expr
(function_call_expression) @call.expr
(object_creation_expression (qualified_name (name) @call.name))
(namespace_definition) @namespace.def
(use_declaration) @import.def
