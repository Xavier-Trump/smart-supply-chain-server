package model

import "testing"

func TestSysUser_TableName(t *testing.T) {
	u := SysUser{}
	if got := u.TableName(); got != "sys_user" {
		t.Errorf("TableName() = %q, want %q", got, "sys_user")
	}
}

func TestSysUser_IsAdmin(t *testing.T) {
	tests := []struct {
		name   string
		userID int64
		want   bool
	}{
		{name: "admin user (ID 1)", userID: 1, want: true},
		{name: "non-admin user (ID 2)", userID: 2, want: false},
		{name: "non-admin user (ID 0)", userID: 0, want: false},
		{name: "non-admin user (ID -1)", userID: -1, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &SysUser{UserID: tt.userID}
			if got := u.IsAdmin(); got != tt.want {
				t.Errorf("IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}
