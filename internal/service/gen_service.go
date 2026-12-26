package service

import (
	"context"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/generator"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
)

type GenTable struct {
	TableName    string `json:"tableName"`
	TableComment string `json:"tableComment"`
}

type GenService struct{ repo *repository.GenRepo }

func NewGenService(repo *repository.GenRepo) *GenService { return &GenService{repo: repo} }

// Tables 列表和单表使用相同的校验，跳过视图、复合主键及无法映射的表。
func (s *GenService) Tables(ctx context.Context, keyword string) ([]GenTable, error) {
	fields, err := s.repo.Columns(ctx, "")
	if err != nil {
		return nil, err
	}
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	tables := make([]GenTable, 0)
	for len(fields) > 0 {
		first := fields[0]
		end := 1
		for end < len(fields) && fields[end].TableName == first.TableName {
			end++
		}
		if strings.Contains(strings.ToLower(first.TableName), keyword) {
			if _, err := genSpec(fields[:end]); err == nil {
				tables = append(tables, GenTable{TableName: first.TableName, TableComment: first.TableComment})
			}
		}
		fields = fields[end:]
	}
	return tables, nil
}

func (s *GenService) Spec(ctx context.Context, table string) (*generator.Spec, error) {
	if !generator.ValidIdentifier(table) {
		return nil, generator.ErrTable
	}
	fields, err := s.repo.Columns(ctx, table)
	if err != nil {
		return nil, err
	}
	return genSpec(fields)
}

func (s *GenService) Generate(ctx context.Context, input generator.Spec) ([]generator.File, error) {
	spec, err := s.Spec(ctx, input.TableName)
	if err != nil {
		return nil, err
	}
	if err = spec.Apply(input); err != nil {
		return nil, err
	}
	return generator.Render(*spec)
}

func genSpec(fields []repository.GenColumn) (*generator.Spec, error) {
	if len(fields) < 2 {
		return nil, generator.ErrTable
	}
	table := fields[0].TableName
	if !generator.ValidIdentifier(table) {
		return nil, generator.ErrTable
	}
	class := genName(table)
	module := strings.ToLower(class)
	if len(module) > 32 {
		module = module[:32]
	}
	// 使用系统表预览时，默认类名与项目已有的 Sys/Wf 实体错开。
	if strings.HasPrefix(class, "Sys") || strings.HasPrefix(class, "Wf") {
		class = "Biz" + class
	}
	if len(class) > 48 {
		class = class[:48]
	}
	spec := generator.Spec{TableName: table, ClassName: class, ModuleName: module, Title: generator.Label(fields[0].TableComment, table)}
	names := make(map[string]bool)
	primaryKeys := 0
	for _, f := range fields {
		if !generator.ValidIdentifier(f.ColumnName) || strings.Contains(strings.ToLower(f.Extra), " generated") {
			return nil, generator.ErrTable
		}
		name := genName(f.ColumnName)
		typ := genType(f)
		// TableName 与模型方法重名，口令字段不进入通用 CRUD 模板。
		if typ == "" || names[name] || name == "TableName" || strings.EqualFold(name, "password") {
			return nil, generator.ErrTable
		}
		names[name] = true
		primary := f.ColumnKey == "PRI"
		if primary {
			primaryKeys++
			if (typ != "int64" && typ != "uint64") || !strings.Contains(f.Extra, "auto_increment") {
				return nil, generator.ErrTable
			}
		}
		spec.Columns = append(spec.Columns, generator.Column{
			ColumnName: f.ColumnName, GoName: name, JSONName: strings.ToLower(name[:1]) + name[1:], GoType: typ,
			Label: generator.Label(f.ColumnComment, f.ColumnName), PrimaryKey: primary, Nullable: f.IsNullable == "YES", Editable: !primary, InList: true,
		})
	}
	if primaryKeys != 1 {
		return nil, generator.ErrTable
	}
	return &spec, nil
}

func genName(identifier string) string {
	var name strings.Builder
	for _, part := range strings.Split(identifier, "_") {
		if part == "" {
			continue
		}
		name.WriteString(strings.ToUpper(part[:1]))
		name.WriteString(part[1:])
	}
	return name.String()
}

func genType(f repository.GenColumn) string {
	switch f.DataType {
	case "tinyint", "smallint", "mediumint", "int", "bigint":
		if f.ColumnType == "tinyint(1)" && f.ColumnKey != "PRI" {
			return "bool"
		}
		if strings.Contains(f.ColumnType, "unsigned") {
			return "uint64"
		}
		return "int64"
	case "float", "double":
		return "float64"
	case "datetime", "timestamp", "date":
		return "time.Time"
	// 定点金额以字符串传输，避免浮点转换影响精度。
	case "decimal", "char", "varchar", "text", "tinytext", "mediumtext", "longtext", "enum", "time":
		return "string"
	default:
		return ""
	}
}
