package symodels

// Modifier 方法、变量、类的修饰符枚举
type Modifier string

// 修饰符常量
const (
	ModifierPublic    Modifier = "public"    // 公共
	ModifierStatic    Modifier = "static"    // 静态
	ModifierAbstract  Modifier = "abstract"  // 抽象
	ModifierProtected Modifier = "protected" // 保护
	ModifierPrivate   Modifier = "private"   // 私有
	ModifierFinal     Modifier = "final"     // 最终
)

// 调用类型常量
type CallKindValue string

const (
	CallKindBuiltin     CallKindValue = "builtin"     // 调用的是内建函数
	CallKindExternal    CallKindValue = "external"    // 调用的是外部函数
	CallKindLocal       CallKindValue = "local"       // 调用的是本文件函数
	CallKindConstructor CallKindValue = "constructor" // 调用的是本文件函数
	CallKindEnum        CallKindValue = "enum"        // 调用的是本文件函数
	CallKindInterface   CallKindValue = "interface"   // 调用的是本文件函数
)

// 方法类型值
type MethodTypeValue string

const (
	MethodTypeGeneral        MethodTypeValue = "general"        // 普通方法
	MethodTypeConstruct      MethodTypeValue = "construct"      // 构造函数
	MethodTypeMagic          MethodTypeValue = "magic"          // 魔术方法
	MethodTypeClass          MethodTypeValue = "class"          // 类方法
	MethodTypeGlobal         MethodTypeValue = "globalCode"     // 全局代码方法类型
	MethodTypeHtmlMixedBlock MethodTypeValue = "htmlMixedBlock" // HTML混合代码块
)

// 变量类别值
type VarCategoryValue string

const (
	VarCategoryField    VarCategoryValue = "field"     // 字段
	VarCategoryLocal    VarCategoryValue = "local"     // 局部变量
	VarCategoryParam    VarCategoryValue = "parameter" // 参数
	VarCategoryProperty VarCategoryValue = "property"  // 属性
	VarCategoryConstant VarCategoryValue = "constant"  // 常量
)

// 全局代码常量
const (
	GlobalCodeName = "GLOBAL_CODE" // 全局代码方法名
)
