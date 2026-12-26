package repository

import (
	"context"

	"gorm.io/gorm"
)

// GenColumn 从当前数据库读取的表结构，不查询业务行和字段默认值。
type GenColumn struct {
	TableName     string
	TableComment  string
	ColumnName    string
	ColumnComment string
	DataType      string
	ColumnType    string
	IsNullable    string
	ColumnKey     string
	Extra         string
}

type GenRepo struct{ db *gorm.DB }

func NewGenRepo(db *gorm.DB) *GenRepo { return &GenRepo{db: db} }

// Columns 预览和下载按表名精确查询，列表按字段顺序分组。
func (r *GenRepo) Columns(ctx context.Context, table string) ([]GenColumn, error) {
	var columns []GenColumn
	query := r.db.WithContext(ctx).Table("information_schema.columns AS c").
		Select("c.TABLE_NAME AS table_name, t.TABLE_COMMENT AS table_comment, " +
			"c.COLUMN_NAME AS column_name, c.COLUMN_COMMENT AS column_comment, " +
			"c.DATA_TYPE AS data_type, c.COLUMN_TYPE AS column_type, " +
			"c.IS_NULLABLE AS is_nullable, c.COLUMN_KEY AS column_key, c.EXTRA AS extra").
		Joins("JOIN information_schema.tables AS t ON t.TABLE_SCHEMA = c.TABLE_SCHEMA AND t.TABLE_NAME = c.TABLE_NAME").
		Where("c.TABLE_SCHEMA = DATABASE() AND t.TABLE_TYPE = 'BASE TABLE'")
	if table != "" {
		query = query.Where("BINARY c.TABLE_NAME = ?", table)
	}
	err := query.Order("c.TABLE_NAME, c.ORDINAL_POSITION").Scan(&columns).Error
	return columns, err
}
