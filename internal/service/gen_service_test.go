package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/generator"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var genColumnHeadings = []string{
	"table_name", "table_comment", "column_name", "column_comment",
	"data_type", "column_type", "is_nullable", "column_key", "extra",
}

func newGenSQLMockService(t *testing.T) (*GenService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建 sqlmock 失败: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock 期望未全部命中: %v", err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(
		mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	if err != nil {
		t.Fatalf("初始化 GORM 失败: %v", err)
	}
	return NewGenService(repository.NewGenRepo(orm)), mock
}

func genColumnRow(table, comment, column, label, dataType, columnType, nullable, key, extra string) repository.GenColumn {
	return repository.GenColumn{
		TableName: table, TableComment: comment, ColumnName: column, ColumnComment: label,
		DataType: dataType, ColumnType: columnType, IsNullable: nullable, ColumnKey: key, Extra: extra,
	}
}

func genMappedColumns() []repository.GenColumn {
	return []repository.GenColumn{
		genColumnRow("biz_order_item", "订单明细", "item_id", "明细编号", "bigint", "bigint unsigned", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_order_item", "订单明细", "order_no", "", "varchar", "varchar(64)", "NO", "", ""),
		genColumnRow("biz_order_item", "订单明细", "enabled", "是否启用", "tinyint", "tinyint(1)", "NO", "", ""),
		genColumnRow("biz_order_item", "订单明细", "amount", "金额", "decimal", "decimal(12,2)", "YES", "", ""),
		genColumnRow("biz_order_item", "订单明细", "weight", "重量", "double", "double", "YES", "", ""),
		genColumnRow("biz_order_item", "订单明细", "occurred_at", "发生时间", "timestamp", "timestamp", "YES", "", ""),
	}
}

func TestGenSpecMapsDatabaseColumns(t *testing.T) {
	spec, err := genSpec(genMappedColumns())
	if err != nil {
		t.Fatalf("生成字段描述失败: %v", err)
	}
	want := &generator.Spec{
		TableName: "biz_order_item", ModuleName: "bizorderitem", ClassName: "BizOrderItem", Title: "订单明细",
		Columns: []generator.Column{
			{ColumnName: "item_id", GoName: "ItemId", JSONName: "itemId", GoType: "uint64", Label: "明细编号", PrimaryKey: true, Editable: false, InList: true},
			{ColumnName: "order_no", GoName: "OrderNo", JSONName: "orderNo", GoType: "string", Label: "order_no", Editable: true, InList: true},
			{ColumnName: "enabled", GoName: "Enabled", JSONName: "enabled", GoType: "bool", Label: "是否启用", Editable: true, InList: true},
			{ColumnName: "amount", GoName: "Amount", JSONName: "amount", GoType: "string", Label: "金额", Nullable: true, Editable: true, InList: true},
			{ColumnName: "weight", GoName: "Weight", JSONName: "weight", GoType: "float64", Label: "重量", Nullable: true, Editable: true, InList: true},
			{ColumnName: "occurred_at", GoName: "OccurredAt", JSONName: "occurredAt", GoType: "time.Time", Label: "发生时间", Nullable: true, Editable: true, InList: true},
		},
	}
	if !reflect.DeepEqual(spec, want) {
		t.Fatalf("字段映射错误\n期望: %#v\n实际: %#v", want, spec)
	}
}

func TestGenSpecRejectsUnsupportedKeysAndTypes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func([]repository.GenColumn)
	}{
		{
			name: "复合主键",
			mutate: func(columns []repository.GenColumn) {
				columns[1].DataType, columns[1].ColumnType = "bigint", "bigint"
				columns[1].ColumnKey, columns[1].Extra = "PRI", "auto_increment"
			},
		},
		{
			name:   "非自增主键",
			mutate: func(columns []repository.GenColumn) { columns[0].Extra = "" },
		},
		{
			name:   "无主键",
			mutate: func(columns []repository.GenColumn) { columns[0].ColumnKey = "" },
		},
		{
			name: "不支持的字段类型",
			mutate: func(columns []repository.GenColumn) {
				columns[1].DataType, columns[1].ColumnType = "blob", "blob"
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			columns := genMappedColumns()
			tt.mutate(columns)
			spec, err := genSpec(columns)
			if !errors.Is(err, generator.ErrTable) || spec != nil {
				t.Fatalf("应拒绝表结构并返回 ErrTable，实际 spec=%#v err=%v", spec, err)
			}
		})
	}
}

func genTestRows(columns ...repository.GenColumn) *sqlmock.Rows {
	rows := sqlmock.NewRows(genColumnHeadings)
	for _, column := range columns {
		rows.AddRow(
			column.TableName, column.TableComment, column.ColumnName, column.ColumnComment,
			column.DataType, column.ColumnType, column.IsNullable, column.ColumnKey, column.Extra,
		)
	}
	return rows
}

func TestGenServiceTablesFiltersUnsupportedTables(t *testing.T) {
	service, mock := newGenSQLMockService(t)
	columns := []repository.GenColumn{
		genColumnRow("biz_composite", "复合键", "first_id", "第一主键", "bigint", "bigint", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_composite", "复合键", "second_id", "第二主键", "bigint", "bigint", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_customer", "客户", "customer_id", "客户编号", "bigint", "bigint", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_customer", "客户", "customer_name", "客户名称", "varchar", "varchar(64)", "NO", "", ""),
		genColumnRow("biz_manual", "手工主键", "manual_id", "主键", "bigint", "bigint", "NO", "PRI", ""),
		genColumnRow("biz_manual", "手工主键", "manual_name", "名称", "varchar", "varchar(64)", "NO", "", ""),
		genColumnRow("biz_order", "订单", "order_id", "订单编号", "bigint", "bigint", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_order", "订单", "order_no", "订单号", "varchar", "varchar(64)", "NO", "", ""),
		genColumnRow("biz_unsupported", "二进制字段", "id", "编号", "bigint", "bigint", "NO", "PRI", "auto_increment"),
		genColumnRow("biz_unsupported", "二进制字段", "payload", "数据", "blob", "blob", "YES", "", ""),
	}
	mock.ExpectQuery(`(?s)SELECT .* FROM information_schema\.columns AS c.*BASE TABLE.*ORDER BY c\.TABLE_NAME, c\.ORDINAL_POSITION`).
		WillReturnRows(genTestRows(columns...))

	tables, err := service.Tables(context.Background(), "")
	if err != nil {
		t.Fatalf("查询可生成表失败: %v", err)
	}
	want := []GenTable{
		{TableName: "biz_customer", TableComment: "客户"},
		{TableName: "biz_order", TableComment: "订单"},
	}
	if !reflect.DeepEqual(tables, want) {
		t.Fatalf("可生成表过滤错误，期望 %#v，实际 %#v", want, tables)
	}
}

func genCustomInput(spec *generator.Spec) generator.Spec {
	input := *spec
	input.Columns = append([]generator.Column(nil), spec.Columns...)
	input.ModuleName = "inventory"
	input.ClassName = "InventoryItem"
	input.Title = "库存物料"
	input.Columns[0].Label = "编号"
	input.Columns[1].Label = "物料编码"
	return input
}

func TestSpecApplyRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*generator.Spec)
		want   error
	}{
		{
			name:   "模块路径穿越",
			mutate: func(input *generator.Spec) { input.ModuleName = "../inventory" },
			want:   generator.ErrOptions,
		},
		{
			name:   "将主键改为可编辑",
			mutate: func(input *generator.Spec) { input.Columns[0].Editable = true },
			want:   generator.ErrSchema,
		},
		{
			name:   "修改只读字段类型",
			mutate: func(input *generator.Spec) { input.Columns[1].GoType = "int64" },
			want:   generator.ErrSchema,
		},
		{
			name:   "过期字段数量",
			mutate: func(input *generator.Spec) { input.Columns = input.Columns[:len(input.Columns)-1] },
			want:   generator.ErrSchema,
		},
		{
			name: "过期字段顺序",
			mutate: func(input *generator.Spec) {
				input.Columns[1], input.Columns[2] = input.Columns[2], input.Columns[1]
			},
			want: generator.ErrSchema,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := genSpec(genMappedColumns())
			if err != nil {
				t.Fatal(err)
			}
			input := genCustomInput(spec)
			tt.mutate(&input)
			if err := spec.Apply(input); !errors.Is(err, tt.want) {
				t.Fatalf("期望错误 %v，实际 %v", tt.want, err)
			}
		})
	}
}

func TestSpecApplyAcceptsCustomConfiguration(t *testing.T) {
	spec, err := genSpec(genMappedColumns())
	if err != nil {
		t.Fatal(err)
	}
	input := genCustomInput(spec)
	input.Title = " 库存物料 "
	input.ModuleName = "stockitem"
	input.ClassName = "StockItem"
	input.Columns[0].Label = " 主键编号 "
	input.Columns[0].InList = false
	input.Columns[1].Label = "物料编码"
	input.Columns[2].Label = "停用标志"
	input.Columns[2].Editable = false
	input.Columns[2].InList = false
	input.Columns[3].Label = "库存金额"
	input.Columns[3].Editable = true
	input.Columns[3].InList = false

	if err := spec.Apply(input); err != nil {
		t.Fatalf("应用自定义配置失败: %v", err)
	}
	if spec.ModuleName != "stockitem" || spec.ClassName != "StockItem" || spec.Title != "库存物料" {
		t.Fatalf("基础配置未更新: %#v", spec)
	}
	checks := []struct {
		column   int
		label    string
		editable bool
		inList   bool
	}{
		{column: 0, label: "主键编号", editable: false, inList: false},
		{column: 1, label: "物料编码", editable: true, inList: true},
		{column: 2, label: "停用标志", editable: false, inList: false},
		{column: 3, label: "库存金额", editable: true, inList: false},
	}
	for _, check := range checks {
		column := spec.Columns[check.column]
		if column.Label != check.label || column.Editable != check.editable || column.InList != check.inList {
			t.Errorf("字段 %s 配置错误: %#v", column.ColumnName, column)
		}
	}
	if spec.Columns[0].GoType != "uint64" || !spec.Columns[0].PrimaryKey || spec.Columns[0].Editable {
		t.Fatalf("主键只读结构被改动: %#v", spec.Columns[0])
	}
}
