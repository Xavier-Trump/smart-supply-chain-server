package generator

import (
	"go/format"
	"strings"
	"testing"
)

func richOrderSpec() Spec {
	return Spec{
		TableName:  "biz_order",
		ModuleName: "order",
		ClassName:  "BizOrder",
		Title:      "订单管理",
		Columns: []Column{
			{ColumnName: "id", GoName: "ID", JSONName: "id", GoType: "int64", Label: "编号", PrimaryKey: true, InList: true},
			{ColumnName: "order_code", GoName: "OrderCode", JSONName: "orderCode", GoType: "string", Label: "订单编号", Editable: true, InList: true},
			{ColumnName: "quantity", GoName: "Quantity", JSONName: "quantity", GoType: "int64", Label: "订单数量", Editable: true, InList: true},
			{ColumnName: "amount", GoName: "Amount", JSONName: "amount", GoType: "float64", Label: "订单金额", Nullable: true, Editable: true, InList: true},
			{ColumnName: "enabled", GoName: "Enabled", JSONName: "enabled", GoType: "bool", Label: "启用状态", Editable: true},
			{ColumnName: "archived", GoName: "Archived", JSONName: "archived", GoType: "bool", Label: "归档状态", Nullable: true, Editable: true},
			{ColumnName: "expected_at", GoName: "ExpectedAt", JSONName: "expectedAt", GoType: "time.Time", Label: "预计时间", Nullable: true, Editable: true, InList: true},
			{ColumnName: "created_at", GoName: "CreatedAt", JSONName: "createdAt", GoType: "time.Time", Label: "创建时间", InList: true},
			{ColumnName: "bill_count", GoName: "BillCount", JSONName: "billCount", GoType: "uint64", Label: "单据数量", Nullable: true, InList: true},
			{ColumnName: "internal_note", GoName: "InternalNote", JSONName: "internalNote", GoType: "string", Label: "内部备注", Nullable: true, Editable: true},
		},
	}
}

func requireGeneratedFile(t *testing.T, files []File, path string) File {
	t.Helper()
	for _, file := range files {
		if file.Path == path {
			return file
		}
	}
	t.Fatalf("未生成文件 %s", path)
	return File{}
}

func requireText(t *testing.T, content string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(content, fragment) {
			t.Errorf("生成内容缺少 %q", fragment)
		}
	}
}

func rejectText(t *testing.T, content string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if strings.Contains(content, fragment) {
			t.Errorf("生成内容不应包含 %q", fragment)
		}
	}
}

func requireSpacedText(t *testing.T, content string, fragments ...string) {
	t.Helper()
	normalized := strings.Join(strings.Fields(content), " ")
	for _, fragment := range fragments {
		normalizedFragment := strings.Join(strings.Fields(fragment), " ")
		if !strings.Contains(normalized, normalizedFragment) {
			t.Errorf("生成内容缺少 %q", fragment)
		}
	}
}

func requireGoFormatted(t *testing.T, file File) {
	t.Helper()
	formatted, err := format.Source([]byte(file.Content))
	if err != nil {
		t.Fatalf("%s 不是合法 Go 源码: %v", file.Path, err)
	}
	if string(formatted) != file.Content {
		t.Fatalf("%s 未经 go/format 格式化", file.Path)
	}
}

func TestRenderBusinessCRUDFiles(t *testing.T) {
	files, err := Render(richOrderSpec())
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	wantPaths := []string{
		"internal/model/generated_order.go",
		"internal/handler/generated_order_handler.go",
		"cmd/server/generated_order_routes.go",
		"smart-supply-chain-ui/src/api/business/order.ts",
		"smart-supply-chain-ui/src/views/business/order/index.vue",
	}
	if len(files) != len(wantPaths) {
		t.Fatalf("生成文件数量错误，期望 %d，实际 %d", len(wantPaths), len(files))
	}
	for _, path := range wantPaths {
		file := requireGeneratedFile(t, files, path)
		rejectText(t, file.Content, "[[", "]]", "<no value>")
	}

	modelFile := requireGeneratedFile(t, files, wantPaths[0])
	requireGoFormatted(t, modelFile)
	requireSpacedText(t, modelFile.Content,
		"import \"time\"",
		"ID int64 `gorm:\"column:id;primaryKey;autoIncrement\" json:\"id,string\"`",
		"OrderCode string `gorm:\"column:order_code;not null\" json:\"orderCode\"`",
		"Quantity int64 `gorm:\"column:quantity;not null\" json:\"quantity\"`",
		"Amount *float64 `gorm:\"column:amount\" json:\"amount\"`",
		"Enabled bool `gorm:\"column:enabled;not null\" json:\"enabled\"`",
		"Archived *bool `gorm:\"column:archived\" json:\"archived\"`",
		"ExpectedAt *time.Time `gorm:\"column:expected_at\" json:\"expectedAt\"`",
		"CreatedAt time.Time `gorm:\"column:created_at;not null\" json:\"createdAt\"`",
		"BillCount *uint64 `gorm:\"column:bill_count\" json:\"billCount\"`",
		"InternalNote *string `gorm:\"column:internal_note\" json:\"internalNote\"`",
		"func (BizOrder) TableName() string",
		`return "biz_order"`,
	)

	handlerFile := requireGeneratedFile(t, files, wantPaths[1])
	requireGoFormatted(t, handlerFile)
	requireText(t, handlerFile.Content,
		"func NewBizOrderHandler(db *gorm.DB) *BizOrderHandler",
		"type createBizOrderRequest struct",
		"type updateBizOrderRequest struct",
		"Order(\"`id` DESC\")",
		"Where(\"`id` = ?\", id)",
		"Where(\"`id` = ?\", request.ID)",
		"Where(\"`id` IN ?\", ids)",
		"Delete(&model.BizOrder{}).Error",
		"response.Page(total, rows)",
		"page-1 > math.MaxInt/size",
	)
	requireSpacedText(t, handlerFile.Content,
		"OrderCode string",
		"Quantity int64",
		"Amount *float64",
		"Enabled bool",
		"Archived *bool",
		"ExpectedAt *time.Time",
		"InternalNote *string",
		`json:"orderCode"`,
		"ID int64",
		`json:"id,string"`,
		`"order_code": request.OrderCode`,
		`"quantity": request.Quantity`,
		`"amount": request.Amount`,
		`"enabled": request.Enabled`,
		`"archived": request.Archived`,
		`"expected_at": request.ExpectedAt`,
		`"internal_note": request.InternalNote`,
	)
	createSection := handlerSection(t, handlerFile.Content, "type createBizOrderRequest struct", "type updateBizOrderRequest struct")
	updateSection := handlerSection(t, handlerFile.Content, "type updateBizOrderRequest struct", "// List")
	rejectText(t, createSection, "CreatedAt", "BillCount", " ID ")
	rejectText(t, updateSection, "CreatedAt", "BillCount")
	addSection := handlerSection(t, handlerFile.Content, "// Add", "// Edit")
	requireText(t, addSection,
		"values := map[string]any{",
		`Create(values).Error`,
		`Model(&model.BizOrder{})`,
	)
	requireSpacedText(t, addSection,
		`"order_code": request.OrderCode`,
		`"quantity": request.Quantity`,
		`"amount": request.Amount`,
		`"enabled": request.Enabled`,
		`"archived": request.Archived`,
		`"expected_at": request.ExpectedAt`,
		`"internal_note": request.InternalNote`,
	)
	rejectText(t, addSection, "Create(&item)", `"created_at"`, `"bill_count"`, `"id"`)
	editHandlerSection := handlerSection(t, handlerFile.Content, "// Edit", "// Remove")
	requireText(t, editHandlerSection, "updates := map[string]any{", "Updates(updates).Error")
	rejectText(t, editHandlerSection, `"created_at"`, `"bill_count"`, `"id"`)

	routesFile := requireGeneratedFile(t, files, wantPaths[2])
	requireGoFormatted(t, routesFile)
	requireText(t, routesFile.Content,
		"func registerBizOrderRoutes(auth *gin.RouterGroup, db *gorm.DB)",
		`handler.NewBizOrderHandler(db)`,
		`auth.Group("/business/order")`,
		`middleware.RequirePermission("business:order:list")`,
		`middleware.RequirePermission("business:order:query")`,
		`middleware.RequirePermission("business:order:add")`,
		`middleware.RequirePermission("business:order:edit")`,
		`middleware.RequirePermission("business:order:remove")`,
	)

	apiFile := requireGeneratedFile(t, files, wantPaths[3])
	requireText(t, apiFile.Content,
		"from '../../types/api'",
		"from '../../utils/request'",
		"export interface BizOrderItem",
		"id: string",
		"orderCode: string",
		"quantity: number",
		"amount: number | null",
		"enabled: boolean",
		"archived: boolean | null",
		"expectedAt: string | null",
		"billCount: number | null",
		"createdAt: string",
		"internalNote: string | null",
		"export interface BizOrderForm",
		"orderCode: string",
		"quantity: number",
		"amount: number | null",
		"enabled: boolean",
		"archived: boolean | null",
		"expectedAt: string | null",
		"internalNote: string | null",
		"export interface CreateBizOrderPayload",
		"export interface UpdateBizOrderPayload extends CreateBizOrderPayload",
		"id: string",
		"url: '/business/order/list'",
		"url: '/business/order'",
		"export function getBizOrder(id: string)",
		"`/business/order/${encodeURIComponent(id)}`",
		"export function deleteBizOrder(ids: string[])",
		"`/business/order/${ids.map(encodeURIComponent).join(',')}`",
	)
	formSection := apiSection(t, apiFile.Content, "export interface BizOrderForm", "export interface CreateBizOrderPayload")
	payloadSection := apiSection(t, apiFile.Content, "export interface CreateBizOrderPayload", "export interface UpdateBizOrderPayload")
	rejectText(t, formSection, "id:", "createdAt", "billCount")
	rejectText(t, payloadSection, "id:", "createdAt", "billCount")

	pageFile := requireGeneratedFile(t, files, wantPaths[4])
	requireText(t, pageFile.Content,
		"business:order:add",
		"business:order:edit",
		"business:order:query",
		"business:order:remove",
		"const selectedIds = ref<string[]>([])",
		"const editingId = ref<string | null>(null)",
		`<el-table-column prop="createdAt" label="创建时间"`,
		`<el-table-column prop="billCount" label="单据数量"`,
		`v-model="form.orderCode"`,
		`v-model="form.quantity"`,
		`v-model="form.amount"`,
		`v-model="form.enabled"`,
		`v-model="form.archived"`,
		`v-model="form.expectedAt"`,
		`v-model="form.internalNote"`,
		`<el-option label="是" :value="true" />`,
		`@clear="form.internalNote = null"`,
		`@click="openEdit(row)"`,
		`@click="remove(row)"`,
	)
	rejectText(t, pageFile.Content,
		`<el-table-column prop="enabled"`,
		`<el-table-column prop="archived"`,
		`<el-table-column prop="internalNote"`,
		`v-model="form.createdAt"`,
		`v-model="form.billCount"`,
	)
	emptyFormSection := apiSection(t, pageFile.Content, "function emptyForm()", "const form = reactive")
	requireText(t, emptyFormSection,
		"orderCode: ''",
		"quantity: 0",
		"amount: null",
		"enabled: false",
		"archived: null",
		"expectedAt: null",
		"internalNote: null",
	)
	rulesSection := apiSection(t, pageFile.Content, "const rules: FormRules = {", "function openCreate()")
	requireText(t, rulesSection, "orderCode: [", "quantity: [", "enabled: [")
	rejectText(t, rulesSection, "amount:", "archived:", "expectedAt:", "internalNote:")
	editSection := apiSection(t, pageFile.Content, "async function openEdit", "async function submit")
	requireText(t, editSection,
		"orderCode: detail.orderCode",
		"amount: detail.amount",
		"archived: detail.archived",
		"expectedAt: detail.expectedAt",
		"internalNote: detail.internalNote",
	)
	rejectText(t, editSection, "??")
}

func TestRenderUint64PrimaryKey(t *testing.T) {
	spec := Spec{
		TableName:  "biz_record",
		ModuleName: "record2",
		ClassName:  "BizRecord",
		Title:      "记录管理",
		Columns: []Column{
			{ColumnName: "record_id", GoName: "RecordID", JSONName: "recordId", GoType: "uint64", Label: "记录编号", PrimaryKey: true, InList: true},
			{ColumnName: "record_name", GoName: "RecordName", JSONName: "recordName", GoType: "string", Label: "记录名称", Editable: true, InList: true},
		},
	}

	files, err := Render(spec)
	if err != nil {
		t.Fatalf("渲染 uint64 主键失败: %v", err)
	}
	modelFile := requireGeneratedFile(t, files, "internal/model/generated_record2.go")
	handlerFile := requireGeneratedFile(t, files, "internal/handler/generated_record2_handler.go")
	apiFile := requireGeneratedFile(t, files, "smart-supply-chain-ui/src/api/business/record2.ts")
	requireGoFormatted(t, modelFile)
	requireGoFormatted(t, handlerFile)
	requireSpacedText(t, modelFile.Content,
		"RecordID uint64 `gorm:\"column:record_id;primaryKey;autoIncrement\" json:\"recordId,string\"`",
	)
	requireText(t, handlerFile.Content,
		`strconv.ParseUint(c.Param("id"), 10, 64)`,
		`strconv.ParseUint(strings.TrimSpace(part), 10, 64)`,
		"ids := make([]uint64, 0, len(parts))",
		"Where(\"`record_id` = ?\", id)",
		"Where(\"`record_id` IN ?\", ids)",
		"Order(\"`record_id` DESC\")",
	)
	requireSpacedText(t, handlerFile.Content,
		"RecordID uint64",
	)
	rejectText(t, handlerFile.Content, "strconv.ParseInt")
	rejectText(t, modelFile.Content, `import "time"`)
	rejectText(t, handlerFile.Content, `"time"`)
	requireText(t, apiFile.Content, "recordId: string", "recordName: string")
	requireText(t, apiFile.Content, "export function getBizRecord(id: string)", "id: string")
}

func TestRenderReservedNames(t *testing.T) {
	spec := Spec{
		TableName:  "biz_group_order",
		ModuleName: "class",
		ClassName:  "BizGroupOrder",
		Title:      "分组订单",
		Columns: []Column{
			{ColumnName: "key", GoName: "Key", JSONName: "key", GoType: "uint64", Label: "主键", PrimaryKey: true, InList: true},
			{ColumnName: "order", GoName: "Order", JSONName: "order", GoType: "string", Label: "排序", Editable: true, InList: true},
			{ColumnName: "group", GoName: "Group", JSONName: "group", GoType: "int64", Label: "分组", Nullable: true, Editable: true},
			{ColumnName: "default", GoName: "Default", JSONName: "default", GoType: "time.Time", Label: "默认时间", Nullable: true, Editable: true, InList: true},
			{ColumnName: "delete", GoName: "Delete", JSONName: "delete", GoType: "bool", Label: "删除标记", Editable: true},
			{ColumnName: "select", GoName: "Select", JSONName: "select", GoType: "string", Label: "选择项", Nullable: true, Editable: true},
			{ColumnName: "function", GoName: "Function", JSONName: "function", GoType: "float64", Label: "函数值", Editable: true},
		},
	}

	files, err := Render(spec)
	if err != nil {
		t.Fatalf("渲染保留字字段失败: %v", err)
	}
	modelFile := requireGeneratedFile(t, files, "internal/model/generated_class.go")
	handlerFile := requireGeneratedFile(t, files, "internal/handler/generated_class_handler.go")
	routesFile := requireGeneratedFile(t, files, "cmd/server/generated_class_routes.go")
	apiFile := requireGeneratedFile(t, files, "smart-supply-chain-ui/src/api/business/class.ts")
	pageFile := requireGeneratedFile(t, files, "smart-supply-chain-ui/src/views/business/class/index.vue")
	for _, file := range []File{modelFile, handlerFile, routesFile} {
		requireGoFormatted(t, file)
	}

	requireSpacedText(t, modelFile.Content,
		"Key uint64 `gorm:\"column:key;primaryKey;autoIncrement\" json:\"key,string\"`",
		"Order string `gorm:\"column:order;not null\" json:\"order\"`",
		"Group *int64 `gorm:\"column:group\" json:\"group\"`",
		"Default *time.Time `gorm:\"column:default\" json:\"default\"`",
		"Delete bool `gorm:\"column:delete;not null\" json:\"delete\"`",
		"Select *string `gorm:\"column:select\" json:\"select\"`",
		"Function float64 `gorm:\"column:function;not null\" json:\"function\"`",
	)
	requireText(t, handlerFile.Content,
		`strconv.ParseUint(c.Param("id"), 10, 64)`,
		"Order(\"`key` DESC\")",
		"Where(\"`key` = ?\", id)",
		"Where(\"`key` = ?\", request.Key)",
	)
	requireSpacedText(t, handlerFile.Content,
		`"order": request.Order`,
		`"group": request.Group`,
		`"default": request.Default`,
		`"delete": request.Delete`,
		`"select": request.Select`,
		`"function": request.Function`,
	)
	requireText(t, routesFile.Content, `auth.Group("/business/class")`)
	requireText(t, apiFile.Content,
		"key: string",
		"order: string",
		"group: number | null",
		"default: string | null",
		"delete: boolean",
		"select: string | null",
		"function: number",
		"export interface CreateBizGroupOrderPayload",
		"export function deleteBizGroupOrder(ids: string[])",
	)
	requireText(t, pageFile.Content,
		`prop="order"`,
		`prop="default"`,
		`v-model="form.order"`,
		`v-model="form.group"`,
		`v-model="form.default"`,
		`v-model="form.delete"`,
		`v-model="form.select"`,
		`v-model="form.function"`,
		`detail.key`,
		`row.key`,
	)
}

func TestRenderRejectsInvalidDescriptor(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Spec)
	}{
		{name: "没有字段", mutate: func(spec *Spec) { spec.Columns = nil }},
		{name: "没有主键", mutate: func(spec *Spec) { spec.Columns[0].PrimaryKey = false }},
		{name: "多个主键", mutate: func(spec *Spec) { spec.Columns[1].PrimaryKey = true }},
		{name: "字符串主键", mutate: func(spec *Spec) { spec.Columns[0].GoType = "string" }},
		{name: "可空主键", mutate: func(spec *Spec) { spec.Columns[0].Nullable = true }},
		{name: "未知类型", mutate: func(spec *Spec) { spec.Columns[1].GoType = "[]byte" }},
		{name: "重复列名", mutate: func(spec *Spec) { spec.Columns[1].ColumnName = spec.Columns[0].ColumnName }},
		{name: "重复Go字段", mutate: func(spec *Spec) { spec.Columns[1].GoName = spec.Columns[0].GoName }},
		{name: "重复JSON字段", mutate: func(spec *Spec) { spec.Columns[1].JSONName = spec.Columns[0].JSONName }},
		{name: "空展示标签", mutate: func(spec *Spec) { spec.Columns[1].Label = "" }},
		{name: "空标题", mutate: func(spec *Spec) { spec.Title = " " }},
		{name: "非法标题字符", mutate: func(spec *Spec) { spec.Title = "订单'管理" }},
		{name: "非法展示标签字符", mutate: func(spec *Spec) { spec.Columns[1].Label = `订单"编号` }},
		{name: "保留模块名", mutate: func(spec *Spec) { spec.ModuleName = "con" }},
		{name: "数字开头模块名", mutate: func(spec *Spec) { spec.ModuleName = "2order" }},
		{name: "非法模块名", mutate: func(spec *Spec) { spec.ModuleName = "../order" }},
		{name: "非法类名", mutate: func(spec *Spec) { spec.ClassName = "order" }},
		{name: "数字开头表名", mutate: func(spec *Spec) { spec.TableName = "2order" }},
		{name: "非法表名", mutate: func(spec *Spec) { spec.TableName = "order;drop" }},
		{name: "非法列名", mutate: func(spec *Spec) { spec.Columns[1].ColumnName = "order-code" }},
		{name: "非法Go字段名", mutate: func(spec *Spec) { spec.Columns[1].GoName = "orderCode" }},
		{name: "与表名方法冲突", mutate: func(spec *Spec) { spec.Columns[1].GoName = "TableName" }},
		{name: "非法JSON字段名", mutate: func(spec *Spec) { spec.Columns[1].JSONName = "order-code" }},
		{name: "主键可编辑", mutate: func(spec *Spec) { spec.Columns[0].Editable = true }},
		{
			name: "没有可编辑字段",
			mutate: func(spec *Spec) {
				for i := range spec.Columns {
					if !spec.Columns[i].PrimaryKey {
						spec.Columns[i].Editable = false
					}
				}
			},
		},
		{
			name: "没有列表字段",
			mutate: func(spec *Spec) {
				for i := range spec.Columns {
					spec.Columns[i].InList = false
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := richOrderSpec()
			tt.mutate(&spec)
			if files, err := Render(spec); err == nil || len(files) != 0 {
				t.Fatalf("无效描述符应返回错误且不生成文件，实际 files=%d err=%v", len(files), err)
			}
		})
	}
}

func handlerSection(t *testing.T, content, startMarker, endMarker string) string {
	t.Helper()
	start := strings.Index(content, startMarker)
	end := strings.Index(content, endMarker)
	if start < 0 || end < 0 || end <= start {
		t.Fatalf("无法定位内容区间 %q 到 %q", startMarker, endMarker)
	}
	return content[start:end]
}

func apiSection(t *testing.T, content, startMarker, endMarker string) string {
	t.Helper()
	return handlerSection(t, content, startMarker, endMarker)
}
