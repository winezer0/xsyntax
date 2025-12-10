; PHP strict queries (rich captures)
(namespace_definition) @namespace.def
(use_declaration) @import.def

((class_declaration
   name: (name) @class.name
) @class.def)

((interface_declaration
   name: (name) @interface.name
) @interface.def)

((trait_declaration
   name: (name) @trait.name
) @trait.def)

((method_declaration
   name: (name) @method.name
   parameters: (parameters (parameter name: (name) @param.name)*)
) @method.def)

((function_definition
   name: (name) @function.name
   parameters: (parameters (parameter name: (name) @param.name)*)
) @function.def)

(function_call_expression) @call.expr
(scoped_call_expression) @call.expr
(object_creation_expression (qualified_name (name) @call.name))
