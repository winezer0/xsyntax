package langsparser

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/xsyntax/mapper"
	"github.com/winezer0/xsyntax/symodels"
	"github.com/winezer0/xutils/utils"
)

func TestParseProjectAndMappingOutput(t *testing.T) {
	cwd, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("Failed to get abs path: %v", err)
	}
	testDataDir := filepath.Join(cwd, "testdata")

	config := &symodels.ParserConfig{
		ProjectPath: testDataDir,
		CacheFile:   "",
		Workers:     1,
	}

	parser, err := NewLangsParser(config)
	if err != nil {
		t.Fatalf("Failed to create parser: %v", err)
	}

	parsedInfosMap, err := parser.ParseProject(testDataDir)
	if err != nil {
		t.Fatalf("Parse project failed: %v", err)
	}
	if len(parsedInfosMap) == 0 {
		t.Fatal("Parsed infos map is empty")
	}
	for path, info := range parsedInfosMap {
		assertNormalizedPath(t, path)
		if info == nil {
			t.Fatalf("Parsed info is nil for %s", path)
		}
		if info.DependInfos == nil {
			t.Fatalf("dependInfos is nil for %s", path)
		}
		assertNormalizedPath(t, info.File)
		for i := range info.MethodInfos {
			assertNormalizedPath(t, info.MethodInfos[i].File)
			if info.MethodInfos[i].Name != "" && info.MethodInfos[i].Start > 0 && info.MethodInfos[i].File == "" {
				t.Fatalf("method file empty: %s %s", info.File, info.MethodInfos[i].Name)
			}
		}
		for i := range info.ClassInfos {
			assertNormalizedPath(t, info.ClassInfos[i].File)
			if info.ClassInfos[i].Name != "" && info.ClassInfos[i].Start > 0 && info.ClassInfos[i].File == "" {
				t.Fatalf("class file empty: %s %s", info.File, info.ClassInfos[i].Name)
			}
			for j := range info.ClassInfos[i].Methods {
				assertNormalizedPath(t, info.ClassInfos[i].Methods[j].File)
				if info.ClassInfos[i].Methods[j].Name != "" && info.ClassInfos[i].Methods[j].Start > 0 && info.ClassInfos[i].Methods[j].File == "" {
					t.Fatalf("class method file empty: %s %s", info.File, info.ClassInfos[i].Methods[j].Name)
				}
			}
		}
	}

	outputDir := os.Getenv("XSYNTAX_OUTPUT_DIR")
	if outputDir == "" {
		outputDir = t.TempDir()
	} else {
		if err := utils.EnsureDir(outputDir, false); err != nil {
			t.Fatalf("Ensure output dir failed: %v", err)
		}
	}
	parseInfoPath := filepath.Join(outputDir, "parseinfo.json")
	if err := utils.SaveJSON(parseInfoPath, parsedInfosMap); err != nil {
		t.Fatalf("Save parseinfo.json failed: %v", err)
	}

	foundGo := false
	foundJs := false
	parseInfoFile, err := os.Open(parseInfoPath)
	if err != nil {
		t.Fatalf("Open parseinfo.json failed: %v", err)
	}
	defer parseInfoFile.Close()
	parseInfoLineCount := 0
	parseInfoReader := bufio.NewReader(parseInfoFile)
	for {
		line, err := parseInfoReader.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		lowerLine := strings.ToLower(line)
		parseInfoLineCount++
		if strings.Contains(lowerLine, "\"file\"") && strings.Contains(lowerLine, "testdata") && strings.Contains(lowerLine, ".go") {
			foundGo = true
		}
		if strings.Contains(lowerLine, "\"file\"") && strings.Contains(lowerLine, "testdata") && strings.Contains(lowerLine, ".js") {
			foundJs = true
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Read parseinfo.json failed: %v", err)
		}
	}
	if parseInfoLineCount == 0 {
		t.Fatal("parseinfo.json has no lines")
	}
	if !foundGo || !foundJs {
		t.Fatalf("Parse results missing expected files, go=%v js=%v", foundGo, foundJs)
	}

	mapBuilder := mapper.NewMapBuilder()
	mappingResult := mapBuilder.BuildAllMaps(parsedInfosMap)
	if err := saveMappingResultMaps(outputDir, mappingResult); err != nil {
		t.Fatalf("Save mapping maps failed: %v", err)
	}

	mapPaths := mappingOutputPaths(outputDir)
	for _, p := range mapPaths {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("Mapping file missing: %s", p)
		}
		lineCount, err := countFileLines(p)
		if err != nil {
			t.Fatalf("Read mapping file failed: %v", err)
		}
		if lineCount == 0 {
			t.Fatalf("Mapping file has no lines: %s", p)
		}
	}

	methodNameCount, err := countJsonKeys(mapPaths["methodNameToIDs"])
	if err != nil {
		t.Fatalf("Read methodNameToIDs failed: %v", err)
	}
	classNameCount, err := countJsonKeys(mapPaths["classNameToIDs"])
	if err != nil {
		t.Fatalf("Read classNameToIDs failed: %v", err)
	}
	calleeCallerCount, err := countJsonKeys(mapPaths["calleeToCallerIDs"])
	if err != nil {
		t.Fatalf("Read calleeToCallerIDs failed: %v", err)
	}
	if methodNameCount == 0 {
		t.Fatal("methodNameToIDs has no entries")
	}
	if classNameCount == 0 {
		t.Fatal("classNameToIDs has no entries")
	}
	if calleeCallerCount == 0 {
		t.Fatal("calleeToCallerIDs has no entries")
	}
}

func saveMappingResultMaps(outputDir string, mappingResult *mapper.MappingResult) error {
	mapOutputs := map[string]interface{}{
		"map_method_name_to_ids.json":       mappingResult.MethodNameToIDs,
		"map_method_id_to_info.json":        mappingResult.MethodIDToInfo,
		"map_class_id_to_info.json":         mappingResult.ClassIDToInfo,
		"map_class_name_to_ids.json":        mappingResult.ClassNameToIDs,
		"map_class_namespace_to_ids.json":   mappingResult.ClassNamespaceToIDs,
		"map_file_to_method_ids.json":       mappingResult.FileToMethodIDs,
		"map_callee_to_caller_ids.json":     mappingResult.CalleeToCallerIDs,
	}
	for name, data := range mapOutputs {
		outputMap := filepath.Join(outputDir, name)
		if err := utils.SaveJSON(outputMap, data); err != nil {
			return err
		}
	}
	return nil
}

func mappingOutputPaths(outputDir string) map[string]string {
	return map[string]string{
		"methodNameToIDs":     filepath.Join(outputDir, "map_method_name_to_ids.json"),
		"methodIDToInfo":      filepath.Join(outputDir, "map_method_id_to_info.json"),
		"classIDToInfo":       filepath.Join(outputDir, "map_class_id_to_info.json"),
		"classNameToIDs":      filepath.Join(outputDir, "map_class_name_to_ids.json"),
		"classNamespaceToIDs": filepath.Join(outputDir, "map_class_namespace_to_ids.json"),
		"fileToMethodIDs":     filepath.Join(outputDir, "map_file_to_method_ids.json"),
		"calleeToCallerIDs":   filepath.Join(outputDir, "map_callee_to_caller_ids.json"),
	}
}

func countJsonKeys(filePath string) (int, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return 0, err
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(content, &data); err != nil {
		return 0, err
	}
	return len(data), nil
}

func countFileLines(filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	lineCount := 0
	for {
		_, err := reader.ReadString('\n')
		lineCount++
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	return lineCount, nil
}

func assertNormalizedPath(t *testing.T, path string) {
	if path == "" {
		return
	}
	if strings.Contains(path, "\\") {
		t.Fatalf("path not normalized: %s", path)
	}
}
