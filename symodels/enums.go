package symodels

// 方法信息字段
type MethodInfoField string

const (
	MethodName          MethodInfoField = "name"           // 方法名
	MethodFullName      MethodInfoField = "fullname"       // 方法全名
	MethodStart         MethodInfoField = "start_line"     // 开始行
	MethodEnd           MethodInfoField = "end_line"       // 结束行
	MethodParams        MethodInfoField = "parameters"     // 参数
	MethodReturns       MethodInfoField = "returns"        // 返回类型
	MethodModifiers     MethodInfoField = "modifiers"      // 修饰符
	MethodIsStatic      MethodInfoField = "is_static"      // 是否静态方法
	MethodIsAbstract    MethodInfoField = "is_abstract"    // 是否抽象方法
	MethodIsPublic      MethodInfoField = "is_public"      // 是否公共方法
	MethodUniqID        MethodInfoField = "uniqId"         // 唯一ID
	MethodCalled        MethodInfoField = "called_methods" // 调用关系
	MethodCalledMethods MethodInfoField = "called_methods" // 调用关系(别名)
	MethodVisibility    MethodInfoField = "visibility"     // 可见性
	MethodType          MethodInfoField = "method_type"    // 方法类型
	MethodFile          MethodInfoField = "file"           // 文件
	MethodReceiver      MethodInfoField = "receiver"       // 其他键值

	MethodIsNative      MethodInfoField = "is_native"      // 是否原生方法
	MethodMaySources    MethodInfoField = "may_sources"    // 可能的来源
	MethodMayNamespaces MethodInfoField = "may_namespaces" // 可能的命名空间
	MethodMayFiles      MethodInfoField = "may_files"      // 可能的文件
	MethodClass         MethodInfoField = "class"          // 类
	MethodNamespace     MethodInfoField = "namespace"      // 命名空间
)

// 参数信息字段
const (
	ParamName    = "name"    // 参数名
	ParamType    = "type"    // 参数类型
	ParamDefault = "default" // 默认值
	ParamIndex   = "index"   // 参数索引
)

// 调用信息字段
const (
	CallName     = "name"       // 调用名
	CallReceiver = "receiver"   // 接收者
	CallFuncName = "func_name"  // 函数名
	CallKindKey  = "call_kind"  // 调用类型键
	CallStart    = "start_line" // 开始行
	CallEnd      = "end_line"   // 结束行
)

// 依赖信息字段
const (
	DepsImports    = "imports"    // 导入
	DepsNamespaces = "namespaces" // 命名空间
)

// 变量信息额外字段
const (
	VarCategory = "category" // 变量类别
	VarDefault  = "default"  // 变量默认值
)

// 方法类型值
const (
	MethodTypeBuiltin   = "builtin"   // 内置方法
	MethodTypeDynamic   = "dynamic"   // 动态方法
	MethodTypeGeneral   = "general"   // 普通方法
	MethodTypeConstruct = "construct" // 构造函数
	MethodTypeMagic     = "magic"     // 魔术方法
	MethodTypeClass     = "class"     // 类方法
)

// 类信息字段
type ClassInfoField string

const (
	ClassName        ClassInfoField = "name"         // 类名
	ClassType        ClassInfoField = "type"         // 类类型
	ClassStart       ClassInfoField = "start_line"   // 开始行
	ClassEnd         ClassInfoField = "end_line"     // 结束行
	ClassMethods     ClassInfoField = "methods"      // 方法列表
	ClassProperties  ClassInfoField = "properties"   // 属性列表
	ClassExtends     ClassInfoField = "extends"      // 继承
	ClassInterfaces  ClassInfoField = "implements"   // 实现接口
	ClassIsAbstract  ClassInfoField = "is_abstract"  // 是否抽象类
	ClassIsInterface ClassInfoField = "is_interface" // 是否接口
	ClassIsEnum      ClassInfoField = "is_enum"      // 是否枚举
	ClassNamespace   ClassInfoField = "namespace"    // 命名空间
	ClassUniqID      ClassInfoField = "uniqId"       // 唯一ID
	ClassModifiers   ClassInfoField = "modifiers"    // 类修饰符
)

// 变量信息字段
type VarInfoField string

const (
	VarName     VarInfoField = "name"       // 变量名
	VarStart    VarInfoField = "start_line" // 开始行
	VarEnd      VarInfoField = "end_line"   // 结束行
	VarType     VarInfoField = "type"       // 类型
	VarNameType VarInfoField = "name_type"  // 名称类型
	VarIsStatic    VarInfoField = "is_static"  // 是否静态变量
	VarIsPublic    VarInfoField = "is_public"  // 是否公共变量
	VarVisibility  VarInfoField = "visibility" // 可见性
)

// Visibility  可见性枚举
type Visibility string

// 可见性常量
const (
	VisibilityPublic    Visibility = "public"    // 公共
	VisibilityPrivate   Visibility = "private"   // 私有
	VisibilityProtected Visibility = "protected" // 保护
)

// Modifier PHP修饰符枚举
type Modifier string

// 修饰符常量
const (
	ModifierPublic    Modifier = "public"    // 公共
	ModifierProtected Modifier = "protected" // 保护
	ModifierPrivate   Modifier = "private"   // 私有
	ModifierStatic    Modifier = "static"    // 静态
	ModifierAbstract  Modifier = "abstract"  // 抽象
	ModifierFinal     Modifier = "final"     // 最终
)

// 全局代码常量
const (
	GlobalCodeName = "GLOBAL_CODE" // 全局代码方法名
	GlobalCodeType = "global_code" // 全局代码方法类型
)

// 块类型字段及值
const (
	BlockTypeKey        = "block_type"
	BlockTypeTopLevel   = "top_level"
	BlockTypeStaticInit = "static_initializer"
)

// 调用类型常量
const (
	CallKindBuiltin  = "builtin"
	CallKindExternal = "external"
	CallKindLocal    = "local"
)
