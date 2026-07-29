package model

import "time"

// SysDept 对标原项目 sys_dept 表，树形存储部门信息
type SysDept struct {
	DeptID     int64      `gorm:"column:dept_id;primaryKey;autoIncrement" json:"deptId"`
	ParentID   int64      `gorm:"column:parent_id;default:0" json:"parentId"`
	Ancestors  string     `gorm:"column:ancestors;type:varchar(2000);default:''" json:"ancestors"`
	DeptName   string     `gorm:"column:dept_name;type:varchar(30);not null" json:"deptName"`
	OrderNum   int        `gorm:"column:order_num;default:0" json:"orderNum"`
	Leader     string     `gorm:"column:leader;type:varchar(20);default:''" json:"leader"`
	Phone      string     `gorm:"column:phone;type:varchar(11);default:''" json:"phone"`
	Email      string     `gorm:"column:email;type:varchar(50);default:''" json:"email"`
	Status     string     `gorm:"column:status;type:char(1);default:'0'" json:"status"`
	DelFlag    string     `gorm:"column:del_flag;type:char(1);default:'0'" json:"delFlag"`
	CreateBy   string     `gorm:"column:create_by;type:varchar(64);default:''" json:"createBy"`
	CreateTime *time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy   string     `gorm:"column:update_by;type:varchar(64);default:''" json:"updateBy"`
	UpdateTime *time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`

	// 以下字段不在数据库中，仅用于前端返回
	ParentName string     `gorm:"-" json:"parentName"` // 父部门名称
	Children   []*SysDept `gorm:"-" json:"children"`   // 子部门列表
}

// TableName 指定表名
func (SysDept) TableName() string {
	return "sys_dept"
}
