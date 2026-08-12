package model

import "testing"

func TestWfForm_TableName(t *testing.T) {
	f := Form{}
	if got := f.TableName(); got != "sys_form" {
		t.Errorf("TableName() = %q, want %q", got, "sys_form")
	}
}

func TestWfDeployForm_TableName(t *testing.T) {
	d := DeployForm{}
	if got := d.TableName(); got != "sys_deploy_form" {
		t.Errorf("TableName() = %q, want %q", got, "sys_deploy_form")
	}
}
