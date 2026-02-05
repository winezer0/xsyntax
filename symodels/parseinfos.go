package symodels

// ParsedInfos 封装了解析结果的映射集合，提供统一的数据访问方法
type ParsedInfos struct {
	ParsedInfoMap map[string]*ParsedInfo
}

// NewParsedInfos 创建新的解析结果集合
func NewParsedInfos(parsedInfos map[string]*ParsedInfo) *ParsedInfos {
	return &ParsedInfos{
		ParsedInfoMap: parsedInfos,
	}
}
