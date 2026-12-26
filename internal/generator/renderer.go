// Package generator 根据已校验的业务表描述符生成 CRUD 代码。
package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"regexp"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

var templates = template.Must(
	template.New("generator").Delims("[[", "]]").ParseFS(templateFiles, "templates/*.tmpl"),
)

var (
	goNamePattern   = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*$`)
	jsonNamePattern = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
)

type renderColumn struct {
	Column
	ModelGoType string
	GormTag     string
	JSONTag     string
	TSType      string
	JSDefault   string
	InputKind   string
}

type renderData struct {
	TableName        string
	ModuleName       string
	ClassName        string
	Title            string
	Primary          renderColumn
	Columns          []renderColumn
	Writable         []renderColumn
	List             []renderColumn
	NeedModelTime    bool
	NeedHandlerTime  bool
	ListPermission   string
	QueryPermission  string
	AddPermission    string
	EditPermission   string
	RemovePermission string
	RoutePrefix      string
}

type outputTemplate struct {
	templateName string
	path         string
	formatGo     bool
}

// Render 将已校验的描述符渲染为可直接写入仓库副本的源码文件。
func Render(spec Spec) ([]File, error) {
	data, err := prepareRenderData(spec)
	if err != nil {
		return nil, err
	}

	outputs := []outputTemplate{
		{templateName: "model.go.tmpl", path: "internal/model/generated_" + spec.ModuleName + ".go", formatGo: true},
		{templateName: "handler.go.tmpl", path: "internal/handler/generated_" + spec.ModuleName + "_handler.go", formatGo: true},
		{templateName: "routes.go.tmpl", path: "cmd/server/generated_" + spec.ModuleName + "_routes.go", formatGo: true},
		{templateName: "api.ts.tmpl", path: "smart-supply-chain-ui/src/api/business/" + spec.ModuleName + ".ts"},
		{templateName: "page.vue.tmpl", path: "smart-supply-chain-ui/src/views/business/" + spec.ModuleName + "/index.vue"},
	}

	files := make([]File, 0, len(outputs))
	for _, output := range outputs {
		var buffer bytes.Buffer
		if err := templates.ExecuteTemplate(&buffer, output.templateName, data); err != nil {
			return nil, fmt.Errorf("渲染模板 %s 失败: %w", output.templateName, err)
		}
		content := buffer.Bytes()
		if output.formatGo {
			content, err = format.Source(content)
			if err != nil {
				return nil, fmt.Errorf("格式化生成文件 %s 失败: %w", output.path, err)
			}
		}
		files = append(files, File{Path: output.path, Content: string(content)})
	}
	return files, nil
}

func prepareRenderData(spec Spec) (*renderData, error) {
	if len(spec.Columns) == 0 {
		return nil, fmt.Errorf("数据表 %q 没有可用字段", spec.TableName)
	}
	title := strings.TrimSpace(spec.Title)
	if !labelText.MatchString(title) {
		return nil, fmt.Errorf("数据表标题 %q 格式错误", spec.Title)
	}
	if !moduleName.MatchString(spec.ModuleName) || reserved.MatchString(spec.ModuleName) {
		return nil, fmt.Errorf("模块名 %q 格式错误", spec.ModuleName)
	}
	if !className.MatchString(spec.ClassName) {
		return nil, fmt.Errorf("类名 %q 格式错误", spec.ClassName)
	}
	if !ValidIdentifier(spec.TableName) {
		return nil, fmt.Errorf("表名 %q 格式错误", spec.TableName)
	}

	data := &renderData{
		TableName:        spec.TableName,
		ModuleName:       spec.ModuleName,
		ClassName:        spec.ClassName,
		Title:            title,
		RoutePrefix:      "/business/" + spec.ModuleName,
		ListPermission:   "business:" + spec.ModuleName + ":list",
		QueryPermission:  "business:" + spec.ModuleName + ":query",
		AddPermission:    "business:" + spec.ModuleName + ":add",
		EditPermission:   "business:" + spec.ModuleName + ":edit",
		RemovePermission: "business:" + spec.ModuleName + ":remove",
		Columns:          make([]renderColumn, 0, len(spec.Columns)),
	}

	seenColumns := make(map[string]struct{}, len(spec.Columns))
	seenGoNames := make(map[string]struct{}, len(spec.Columns))
	seenJSONNames := make(map[string]struct{}, len(spec.Columns))
	primaryCount := 0

	for _, column := range spec.Columns {
		if !ValidIdentifier(column.ColumnName) {
			return nil, fmt.Errorf("字段 %q 的列名格式错误", column.ColumnName)
		}
		if !goNamePattern.MatchString(column.GoName) {
			return nil, fmt.Errorf("字段 %q 的 Go 名称 %q 格式错误", column.ColumnName, column.GoName)
		}
		if column.GoName == "TableName" {
			return nil, fmt.Errorf("字段 %q 的 Go 名称与 TableName 方法冲突", column.ColumnName)
		}
		if !jsonNamePattern.MatchString(column.JSONName) {
			return nil, fmt.Errorf("字段 %q 的 JSON 名称 %q 格式错误", column.ColumnName, column.JSONName)
		}
		label := strings.TrimSpace(column.Label)
		if !labelText.MatchString(label) {
			return nil, fmt.Errorf("字段 %q 的展示名称 %q 格式错误", column.ColumnName, column.Label)
		}
		if _, exists := seenColumns[column.ColumnName]; exists {
			return nil, fmt.Errorf("列名 %q 重复", column.ColumnName)
		}
		if _, exists := seenGoNames[column.GoName]; exists {
			return nil, fmt.Errorf("Go 字段名 %q 重复", column.GoName)
		}
		if _, exists := seenJSONNames[column.JSONName]; exists {
			return nil, fmt.Errorf("JSON 字段名 %q 重复", column.JSONName)
		}
		seenColumns[column.ColumnName] = struct{}{}
		seenGoNames[column.GoName] = struct{}{}
		seenJSONNames[column.JSONName] = struct{}{}

		column.Label = label
		rendered, err := prepareColumn(column)
		if err != nil {
			return nil, err
		}
		if column.PrimaryKey {
			primaryCount++
			if column.Nullable {
				return nil, fmt.Errorf("主键 %q 不能为可空字段", column.ColumnName)
			}
			if column.GoType != "int64" && column.GoType != "uint64" {
				return nil, fmt.Errorf("主键 %q 只支持整型自增", column.ColumnName)
			}
			if column.Editable {
				return nil, fmt.Errorf("主键 %q 不能同时配置为可编辑", column.ColumnName)
			}
			data.Primary = rendered
		} else if column.Editable {
			data.Writable = append(data.Writable, rendered)
		}
		if column.InList {
			data.List = append(data.List, rendered)
		}
		if column.GoType == "time.Time" {
			data.NeedModelTime = true
			if column.Editable {
				data.NeedHandlerTime = true
			}
		}
		data.Columns = append(data.Columns, rendered)
	}

	if primaryCount != 1 {
		return nil, fmt.Errorf("数据表 %q 必须且只能有一个主键", spec.TableName)
	}
	if len(data.Writable) == 0 {
		return nil, fmt.Errorf("数据表 %q 至少需要一个可编辑字段", spec.TableName)
	}
	if len(data.List) == 0 {
		return nil, fmt.Errorf("数据表 %q 至少需要一个列表字段", spec.TableName)
	}
	return data, nil
}

func prepareColumn(column Column) (renderColumn, error) {
	rendered := renderColumn{Column: column}
	switch column.GoType {
	case "int64", "uint64", "float64":
		rendered.TSType = "number"
		rendered.JSDefault = "0"
		rendered.InputKind = "number"
	case "string":
		rendered.TSType = "string"
		rendered.JSDefault = "''"
		rendered.InputKind = "text"
	case "bool":
		rendered.TSType = "boolean"
		rendered.JSDefault = "false"
		rendered.InputKind = "switch"
	case "time.Time":
		rendered.TSType = "string"
		rendered.JSDefault = "''"
		rendered.InputKind = "datetime"
	default:
		return renderColumn{}, fmt.Errorf("字段 %q 的 Go 类型 %q 不受支持", column.ColumnName, column.GoType)
	}

	rendered.ModelGoType = column.GoType
	rendered.JSONTag = column.JSONName
	if column.Nullable {
		rendered.ModelGoType = "*" + column.GoType
		rendered.TSType += " | null"
		rendered.JSDefault = "null"
	}
	rendered.GormTag = "column:" + column.ColumnName
	if column.PrimaryKey {
		rendered.GormTag += ";primaryKey;autoIncrement"
		rendered.JSONTag += ",string"
		// 整数主键用 JSON 字符串传输，避免 JavaScript Number 精度丢失。
		rendered.TSType = "string"
	} else if !column.Nullable {
		rendered.GormTag += ";not null"
	}
	return rendered, nil
}
