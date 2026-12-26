// generator 包按当前数据库中的表结构生成 Go 和 Vue 代码。
package generator

import (
	"errors"
	"regexp"
	"strings"
)

// Spec 预览与下载共用的生成配置
type Spec struct {
	TableName  string   `json:"tableName"`
	ModuleName string   `json:"moduleName"`
	ClassName  string   `json:"className"`
	Title      string   `json:"title"`
	Columns    []Column `json:"columns"`
}

type Column struct {
	ColumnName string `json:"columnName"`
	GoName     string `json:"goName"`
	JSONName   string `json:"jsonName"`
	GoType     string `json:"goType"`
	Label      string `json:"label"`
	PrimaryKey bool   `json:"primaryKey"`
	Nullable   bool   `json:"nullable"`
	Editable   bool   `json:"editable"`
	InList     bool   `json:"inList"`
}

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

var (
	identifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	moduleName = regexp.MustCompile(`^[a-z][a-z0-9]{0,31}$`)
	className  = regexp.MustCompile(`^[A-Z][A-Za-z0-9]{0,47}$`)
	labelText  = regexp.MustCompile(`^[\p{Han}A-Za-z0-9_ ]{1,64}$`)
	reserved   = regexp.MustCompile(`^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
	ErrTable   = errors.New("请选择当前库中支持的表，要求整数自增单主键和常用字段类型")
	ErrSchema  = errors.New("字段配置与当前表结构不一致，请重新选择表")
	ErrOptions = errors.New("请检查模块名、类名和显示名称，并至少保留一个可编辑字段和一个列表字段")
)

// ValidIdentifier 表名、列名还会作为生成代码中的标识符，因此限制字符范围。
func ValidIdentifier(name string) bool { return identifier.MatchString(name) }

func Label(comment, fallback string) string {
	comment = strings.TrimSpace(comment)
	if labelText.MatchString(comment) {
		return comment
	}
	return fallback
}

// Apply 将可编辑项合并到服务端重新读取的表结构中，避免从请求体引入任意代码或路径。
func (s *Spec) Apply(input Spec) error {
	input.Title = strings.TrimSpace(input.Title)
	if !moduleName.MatchString(input.ModuleName) || reserved.MatchString(input.ModuleName) || !className.MatchString(input.ClassName) || !labelText.MatchString(input.Title) {
		return ErrOptions
	}
	if s.TableName != input.TableName || len(s.Columns) != len(input.Columns) {
		return ErrSchema
	}
	var editable, visible bool
	for i, field := range input.Columns {
		col := &s.Columns[i]
		if field.ColumnName != col.ColumnName || field.GoName != col.GoName || field.JSONName != col.JSONName ||
			field.GoType != col.GoType || field.Nullable != col.Nullable || field.PrimaryKey != col.PrimaryKey ||
			(field.Editable && col.PrimaryKey) {
			return ErrSchema
		}
		label := strings.TrimSpace(field.Label)
		if !labelText.MatchString(label) {
			return ErrOptions
		}
		col.Label, col.Editable, col.InList = label, field.Editable, field.InList
		editable = editable || col.Editable
		visible = visible || col.InList
	}
	if !editable || !visible {
		return ErrOptions
	}
	s.ModuleName, s.ClassName, s.Title = input.ModuleName, input.ClassName, input.Title
	return nil
}
