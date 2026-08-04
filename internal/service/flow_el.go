// service 层的自定义表达式函数装配
// 对标原项目 FlowEl.java（@Component 注入 ISysUserService/ISysDeptService 查库）
//
// 分层说明：
//   bpmn 包是纯函数引擎，不依赖 repository/DB
//   FlowEl 的查询能力（查用户、查角色）由本文件在 service 层实现并注入
//   service 层把组装好的 flowEl 函数对象交给 bpmn.BuildEnv 放进求值环境
package service

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
)

// 部门负责人角色名常量
// 与流程图中写死的中文角色名一致，对标原项目 FlowEl.findDeptLeader 里的 "部门负责人"
const deptLeaderRoleName = "部门负责人"

// FlowElBuilder 自定义表达式函数工厂
// 持有查库所需的仓库，组装出 bpmn.FlowEl 函数对象
// 对标原项目 FlowEl 的字段注入（@Resource ISysDeptService + @Autowired ISysUserService）
type FlowElBuilder struct {
	userRepo *repository.UserRepo
	roleRepo *repository.RoleRepo
}

// NewFlowElBuilder 创建自定义表达式函数工厂
func NewFlowElBuilder(userRepo *repository.UserRepo, roleRepo *repository.RoleRepo) *FlowElBuilder {
	return &FlowElBuilder{userRepo: userRepo, roleRepo: roleRepo}
}

// Build 组装 FlowEl 自定义函数对象
// 返回的 *bpmn.FlowEl 需放入 bpmn.BuildEnv 的 customFuncs 参数中参与表达式求值
func (b *FlowElBuilder) Build() *bpmn.FlowEl {
	return &bpmn.FlowEl{
		// FindDeptLeader 查询发起人所在部门的部门负责人
		// 对标原项目 FlowEl.findDeptLeader(Long userId)：
		//   1. 按 userId 查发起人 → 取 deptId
		//   2. 查该部门下的所有用户
		//   3. 遍历用户角色，找角色名为"部门负责人"的用户 → 返回其 userId
		//   4. 找不到返回 nil（对应 Java 返回 null）
		FindDeptLeader: b.findDeptLeader,
	}
}

// findDeptLeader 按发起人 userId 查其所在部门的部门负责人
// 入参 userID 是 interface{}：流程变量 INITIATOR 在 GetProcessVariables 中会被解析成 float64，
// 这里做一次类型归一（float64/int64/int/string 都兼容）
func (b *FlowElBuilder) findDeptLeader(userID interface{}) (interface{}, error) {
	uid := toInt64(userID)
	if uid <= 0 {
		// 发起人ID非法（INITIATOR 缺失或格式错误），视为找不到负责人
		log.Printf("[WARN] flowEl.findDeptLeader: 发起人ID无效 %v", userID)
		return nil, nil
	}

	// 1. 查发起人，取部门ID
	user, err := b.userRepo.GetByID(uid)
	if err != nil {
		log.Printf("[WARN] flowEl.findDeptLeader: 查询发起人 %d 失败: %v", uid, err)
		return nil, nil
	}
	if user.DeptID == nil {
		log.Printf("[WARN] flowEl.findDeptLeader: 发起人 %d 未分配部门", uid)
		return nil, nil
	}
	deptID := *user.DeptID

	// 2. 查该部门下的所有未删除用户
	users, err := b.userRepo.ListAll(repository.UserFilter{DeptID: &deptID})
	if err != nil {
		log.Printf("[WARN] flowEl.findDeptLeader: 查询部门 %d 用户失败: %v", deptID, err)
		return nil, nil
	}

	// 3. 遍历部门用户，找角色名为"部门负责人"的用户（返回第一个）
	for i := range users {
		leaderID, ok := b.userIsDeptLeader(&users[i])
		if ok {
			log.Printf("[INFO] flowEl.findDeptLeader: 发起人 %d 所在部门 %d 的负责人为 %d", uid, deptID, leaderID)
			return leaderID, nil
		}
	}

	// 4. 部门下没有部门负责人，返回 nil（表达式求值为 null）
	log.Printf("[INFO] flowEl.findDeptLeader: 部门 %d 下未找到部门负责人", deptID)
	return nil, nil
}

// userIsDeptLeader 判断指定用户是否拥有"部门负责人"角色
// 对标原项目内层循环：遍历用户角色列表，用 equals 比较角色名
func (b *FlowElBuilder) userIsDeptLeader(user *model.SysUser) (int64, bool) {
	roleIDs, err := b.roleRepo.GetRoleIDsByUserID(user.UserID)
	if err != nil {
		log.Printf("[WARN] flowEl.findDeptLeader: 查询用户 %d 角色失败: %v", user.UserID, err)
		return 0, false
	}
	for _, roleID := range roleIDs {
		role, err := b.roleRepo.GetByID(roleID)
		if err != nil {
			continue
		}
		if role.RoleName == deptLeaderRoleName {
			return user.UserID, true
		}
	}
	return 0, false
}

// GroupToUsers 按角色标识展开候选人（candidateGroups 模式查库实现）
// 入参 group 是 BPMN 属性 candidateGroups 里的角色标识，优先按角色ID匹配，兼容按角色名
// 返回该角色下的所有用户ID字符串列表（含数字、角色名两种入参形态）
// 对标原项目前端把角色 roleId 写入 candidateGroups，运行时按角色查用户
func (b *FlowElBuilder) GroupToUsers(group string) []string {
	if strings.TrimSpace(group) == "" {
		return nil
	}

	// 1. 优先按角色ID精确匹配
	if roleID, err := strconv.ParseInt(strings.TrimSpace(group), 10, 64); err == nil {
		if role, err := b.roleRepo.GetByID(roleID); err == nil && role.RoleID != 0 {
			return b.userIDsOfRole(roleID)
		}
		// 角色不存在（可能已删除），返回空
		return nil
	}

	// 2. 兼容按角色名匹配（候选组配置里写的是角色名）
	roles, err := b.roleRepo.ListAll(repository.RoleFilter{RoleName: group})
	if err != nil || len(roles) == 0 {
		log.Printf("[WARN] candidateGroups 角色 %q 不存在，候选人为空", group)
		return nil
	}
	return b.userIDsOfRole(roles[0].RoleID)
}

// userIDsOfRole 查指定角色下的所有用户ID（字符串形式）
func (b *FlowElBuilder) userIDsOfRole(roleID int64) []string {
	users, _, err := b.userRepo.ListAllocatedByRole(roleID, repository.UserFilter{})
	if err != nil {
		log.Printf("[WARN] candidateGroups 查询角色 %d 用户失败: %v", roleID, err)
		return nil
	}
	ids := make([]string, 0, len(users))
	for i := range users {
		ids = append(ids, fmt.Sprintf("%d", users[i].UserID))
	}
	return ids
}

// ToInt64 将表达式传入的 userId 统一转为 int64
// 导出包装：供 service_test 包单测使用，逻辑同 toInt64
func ToInt64(v interface{}) int64 {
	return toInt64(v)
}

// toInt64 将表达式传入的 userId 统一转为 int64
// 兼容 float64（流程变量解析结果）、int64/int（内存构造的变量）、string（外部传入）
func toInt64(v interface{}) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case string:
		// 字符串型用户ID（如 "100"），尝试解析，失败返回 0
		var id int64
		if _, err := fmt.Sscanf(n, "%d", &id); err != nil {
			return 0
		}
		return id
	default:
		return 0
	}
}
