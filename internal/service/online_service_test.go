package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/google/uuid"
)

// 验证登录服务写入的终端信息可以在在线列表中回显
func TestOnlineService_LoginClient(t *testing.T) {
	previous := config.Cfg
	t.Cleanup(func() { config.Cfg = previous })
	resetConfig()
	client, cleanup := newTokenTestClient(t)
	defer cleanup()
	user := model.SysUser{UserID: 1, UserName: "admin", Password: bcryptHash(t, "demo123")}
	users := &fakeUserRepo{getByUserNameFunc: func(string) (*model.SysUser, error) {
		return &user, nil
	}}
	login := NewLoginService(users, NewTokenService(client), client, nil, nil)
	ctx := WithLoginClient(context.Background(), "Edge", "Windows", "内网IP")
	_, err := login.Login(ctx, &model.LoginBody{Username: user.UserName, Password: "demo123"}, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := NewOnlineService(client, nil).List(ctx, "127.0.0.1", user.UserName)
	if err != nil || len(rows) != 1 {
		t.Fatalf("应查询到刚登录的会话，实际 %d 条，错误 %v", len(rows), err)
	}
	if rows[0].Browser != "Edge" || rows[0].OS != "Windows" || rows[0].LoginLocation != "内网IP" {
		t.Fatal("登录终端信息未正确回显")
	}
}

// 旧会话没有终端字段，一次查询可能跨多轮扫描，同部门只加载一次
func TestOnlineService_List(t *testing.T) {
	client, cleanup := newTokenTestClient(t)
	defer cleanup()
	ctx := context.Background()
	deptID := int64(12)
	queries := 0
	depts := &mockDeptRepo{listAllFn: func(repository.DeptFilter) ([]model.SysDept, error) {
		queries++
		return []model.SysDept{{DeptID: deptID, DeptName: "研发部"}}, nil
	}}
	svc := NewOnlineService(client, depts)
	user := model.LoginUser{UserID: 2, UserName: "alice", IPAddr: "10.0.0.1", DeptID: &deptID}
	store := func() {
		t.Helper()
		user.Token = uuid.NewString()
		data, err := json.Marshal(user)
		if err != nil {
			t.Fatal(err)
		}
		if err := client.Set(ctx, onlineTokenPrefix+user.Token, data, time.Minute).Err(); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now().Add(-time.Minute).UnixMilli()
	for i := range 105 {
		user.LoginTime = start + int64(i)
		store()
	}
	user.UserName = "alice2"
	store()
	user.UserName = "alice"
	user.IPAddr = "10.0.0.10"
	store()
	user.IPAddr = "10.0.0.1"
	user.ExpireTime = start
	store()
	if err := client.Set(ctx, onlineTokenPrefix+uuid.NewString(), "{", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	rows, err := svc.List(ctx, "10.0.0.1", "alice")
	if err != nil || len(rows) != 105 || queries != 1 {
		t.Fatalf("在线列表 %d 条，部门查询 %d 次，错误 %v", len(rows), queries, err)
	}
	for i, row := range rows {
		if row.LoginTime != start+104-int64(i) || row.DeptName != "研发部" || row.Browser != "未知" {
			t.Fatalf("第 %d 条旧会话回显或排序错误", i+1)
		}
	}
	rows, err = svc.List(ctx, "", "nobody")
	if err != nil || rows == nil || len(rows) != 0 || queries != 1 {
		t.Fatal("无匹配会话时应返回空数组并跳过部门查询")
	}
}

// 扫描之后会话恰好过期或被强退，仍应保留同批其他会话
func TestOnlineService_ExpiredDuringScan(t *testing.T) {
	client, cleanup := newTokenTestClient(t)
	defer cleanup()
	ctx := context.Background()
	user := model.LoginUser{Token: uuid.NewString(), UserName: "alice"}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	key := onlineTokenPrefix + user.Token
	if err := client.Set(ctx, key, data, time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	users, err := NewOnlineService(client, nil).readSessions(ctx, []string{onlineTokenPrefix + uuid.NewString(), key})
	if err != nil || len(users) != 1 || users[0].UserName != user.UserName {
		t.Fatal("会话过期不应影响同批其他用户")
	}
}
