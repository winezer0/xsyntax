; Python light queries
(import_statement) @import.def
(import_from_statement) @import.def
(function_definition name: (identifier) @function.name) @function.def
(class_definition name: (identifier) @class.name) @class.def
(call function: (identifier) @call.name)
(call function: (attribute attribute: (identifier) @call.name))
