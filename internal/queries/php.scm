;; =============================================================================
;; PHP Syntax Queries for XParser
;; =============================================================================

;; -----------------------------------------------------------------------------
;; Namespace Definition
;; -----------------------------------------------------------------------------
(namespace_definition
  name: (namespace_name) @namespace.name
) @namespace.def

;; -----------------------------------------------------------------------------
;; Import Declarations
;; -----------------------------------------------------------------------------
(namespace_use_declaration) @import.use
(include_expression) @import.include
(require_expression) @import.require

;; -----------------------------------------------------------------------------
;; Class/Interface Definitions
;; -----------------------------------------------------------------------------
(class_declaration
  (final_modifier)? @class.modifier.final
  (abstract_modifier)? @class.modifier.abstract
  (readonly_modifier)? @class.modifier.readonly
  name: (name) @class.name
  (base_clause (qualified_name) @class.extends)?
  (class_interface_clause (qualified_name) @class.implements)?
) @class.def

(interface_declaration
  name: (name) @interface.name
  (base_clause (qualified_name) @interface.extends)?
) @interface.def

;; -----------------------------------------------------------------------------
;; Method/Function Definitions
;; -----------------------------------------------------------------------------
(method_declaration
  name: (name) @method.name
  parameters: (formal_parameters)? @method.params_node
  return_type: (_)? @method.return_type
  body: (compound_statement)? @method.body
) @method.def

(function_definition
  name: (name) @function.name
  parameters: (formal_parameters)? @function.params_node
  return_type: (_)? @function.return_type
  body: (compound_statement)? @function.body
) @function.def

;; -----------------------------------------------------------------------------
;; Method Modifiers & Visibility (Run on method_declaration node)
;; -----------------------------------------------------------------------------
(method_declaration
  (visibility_modifier) @method.visibility
)

(method_declaration
  (static_modifier) @method.modifier.static
)
(method_declaration
  (abstract_modifier) @method.modifier.abstract
)
(method_declaration
  (final_modifier) @method.modifier.final
)
(method_declaration
  (readonly_modifier) @method.modifier.readonly
)

;; -----------------------------------------------------------------------------
;; Parameters (Run on formal_parameters node)
;; -----------------------------------------------------------------------------
(simple_parameter
  type: (_)? @param.type
  name: (variable_name) @param.name
  default_value: (_)? @param.default
) @param.def

(variadic_parameter
  type: (_)? @param.type
  name: (variable_name) @param.name
) @param.variadic

;; -----------------------------------------------------------------------------
;; Class Members (Properties)
;; -----------------------------------------------------------------------------
(property_declaration
  (visibility_modifier)? @property.visibility
  (static_modifier)? @property.static
  (readonly_modifier)? @property.readonly
  (property_element
    (variable_name) @property.name
    default_value: (_)? @property.default
  )
) @property.def

;; -----------------------------------------------------------------------------
;; Variables
;; -----------------------------------------------------------------------------
(variable_name) @variable
(const_declaration) @constant

;; -----------------------------------------------------------------------------
;; Function Calls
;; -----------------------------------------------------------------------------
(function_call_expression
  function: [(name) (qualified_name)] @call.name
) @call
(member_call_expression
  name: (name) @call.name
) @call
(scoped_call_expression
  name: (name) @call.name
) @call
(object_creation_expression
  [(name) (qualified_name)] @call.name
) @call
