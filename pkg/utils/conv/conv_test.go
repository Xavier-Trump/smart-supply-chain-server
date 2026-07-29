package conv

import "testing"

func TestParseInt(t *testing.T) {
	tests := []struct {
		name       string
		val        string
		defaultVal int
		want       int
		wantErr    bool
	}{
		// 正常值
		{name: "正常数字", val: "123", defaultVal: 0, want: 123, wantErr: false},
		{name: "零", val: "0", defaultVal: 5, want: 0, wantErr: false},
		{name: "负数", val: "-42", defaultVal: 0, want: -42, wantErr: false},
		// 空值返回默认值
		{name: "空字符串", val: "", defaultVal: 10, want: 10, wantErr: false},
		{name: "空字符串默认0", val: "", defaultVal: 0, want: 0, wantErr: false},
		// 非法值
		{name: "非数字字符串", val: "abc", defaultVal: 10, want: 10, wantErr: true},
		{name: "浮点数字符串", val: "3.14", defaultVal: 0, want: 0, wantErr: true},
		{name: "空格字符串", val: "  ", defaultVal: 5, want: 5, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseInt(tt.val, tt.defaultVal)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseInt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInt64(t *testing.T) {
	tests := []struct {
		name       string
		val        string
		defaultVal int64
		want       int64
		wantErr    bool
	}{
		{name: "正常数字", val: "9999999999", defaultVal: 0, want: 9999999999, wantErr: false},
		{name: "空字符串", val: "", defaultVal: 100, want: 100, wantErr: false},
		{name: "非法值", val: "xyz", defaultVal: 0, want: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseInt64(tt.val, tt.defaultVal)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseInt64() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseInt64() = %v, want %v", got, tt.want)
			}
		})
	}
}
