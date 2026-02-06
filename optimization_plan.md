# 解析器与映射关系逐步优化方案（按影响范围分级）

## 目标
- 统一各语言解析器输出字段的类型与含义，提高跨语言一致性。
- 完善方法与类的关联信息，提升 mapper 的索引准确性。
- 保持改动最小可用原则，按影响范围分阶段实施与验证。

## 阶段划分

### 阶段一（低影响，跨文件少量改动）
- 统一全局方法的可见性字段类型为数组
  - 将各语言中构造的 GLOBAL_CODE 方法的 `methodModifiers` 从字符串统一为字符串数组（如 `["public"]`）。
  - 影响文件：
    - internal/parse_js/js_analyze.go
    - internal/parse_ts/ts_analyze.go
    - internal/parse_py/python_analyze.go
    - internal/parse_go/go_analyze.go
    - internal/parse_java/java_analyze.go
  - 风险评估：现有测试基本不校验类型细节，变更风险低。
  - 预期收益：下游统一处理 `methodModifiers`，避免类型分歧。

- 为全局方法补充方法全名字段
  - 在 GLOBAL_CODE 方法信息中补充 `methodFullName = "GLOBAL_CODE"`。
  - 影响文件与风险同上，收益为查询与展示一致性增强。

### 阶段二（中影响，逻辑增强但改动点集中）
- 在类/方法链接时填充方法全名字段
  - 在 `linkMethodsToClasses`（或等效）阶段，当方法归属类已确定时，填充 `methodFullName = "<ClassName>.<MethodName>"`。
  - 影响文件：
    - internal/parse_js/js_analyze.go
    - internal/parse_java/java_linker.go
    - internal/parse_csharp/csharp_analyze.go
    - internal/parse_go/go_analyze.go
  - 风险评估：仅新增字段，不改变既有逻辑，风险低。
  - 预期收益：mapper 的 `BuildClassMethodFullnameClassIDsMap` 索引更有用，跨类重名方法定位更准确。

### 阶段三（可选增强，后续迭代）
- 统一变量修饰符字段类型为数组
  - 对 `varModifiers` 进行与方法修饰符同样的统一处理。
  - 影响范围：多语言变量解析器，需逐个评估使用场景。
  - 风险评估：中等。

- ASPX 代码块语言路由（C#/VB 深解析）
  - 基于 `DependInfos["language"]` 将脚本块投递到对应语言解析器，以获得更细粒度的方法与调用。
  - 风险评估：高，涉及跨解析器调用与数据合并。

## 验证与发布
- 执行 `go test ./...` 进行全仓测试验证。
- 确认新增字段未破坏现有逻辑，观察 mapper 相关测试与调用者/被调用者检索是否稳定。
- 逐步合入，确保每阶段均可独立回滚。

## 本次实施范围
- 实施阶段一与阶段二。
- 阶段三暂列为后续迭代事项，不在本次修改范围内。

