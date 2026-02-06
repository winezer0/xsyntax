module github.com/winezer0/xsyntax

go 1.25.5

require (
	github.com/jessevdk/go-flags v1.6.1
	github.com/tree-sitter/go-tree-sitter v0.25.0
	github.com/tree-sitter/tree-sitter-c_sharp v0.0.0-00010101000000-000000000000
	github.com/tree-sitter/tree-sitter-go v0.25.0
	github.com/tree-sitter/tree-sitter-html v0.23.2
	github.com/tree-sitter/tree-sitter-java v0.23.5
	github.com/tree-sitter/tree-sitter-javascript v0.25.0
	github.com/tree-sitter/tree-sitter-php v0.24.2
	github.com/tree-sitter/tree-sitter-python v0.25.0
	github.com/tree-sitter/tree-sitter-typescript v0.23.2
	github.com/winezer0/xutils v0.0.9-0.20260206030202-5b9419ae5e3b
)

require (
	github.com/mattn/go-pointer v0.0.1 // indirect
	github.com/mitchellh/colorstring v0.0.0-20190213212951-d06e56a500db // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/saintfish/chardet v0.0.0-20230101081208-5e3ef4b5456d // indirect
	github.com/schollz/progressbar/v3 v3.19.0 // indirect
	github.com/winezer0/xcanvas v0.1.8-0.20260204120510-608f5bd45943 // indirect
	github.com/winezer0/xchecker v0.0.10-0.20260206032843-12d3f7244f98 // indirect
	github.com/winezer0/xscanner v0.1.4-0.20260206032514-63d8c1ad1a38 // indirect
	github.com/winezer0/xverifier v0.0.6-0.20260206033255-f4a583970ad2 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.27.1 // indirect
	golang.org/x/sys v0.40.0 // indirect
	golang.org/x/term v0.39.0 // indirect
	golang.org/x/text v0.33.0 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/tree-sitter/tree-sitter-c_sharp => github.com/tree-sitter/tree-sitter-c-sharp v0.23.0

replace github.com/tree-sitter/tree-sitter-typescript/bindings/go => github.com/tree-sitter/tree-sitter-typescript v0.23.2
