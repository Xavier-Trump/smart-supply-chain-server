// conv 包定义基础类型转换工具，与框架无关，可在任意位置复用
package conv

import (
	"strconv"
)

// ParseInt 将字符串转为 int，空值返回默认值
func ParseInt(val string, defaultVal int) (int, error) {
	if val == "" {
		return defaultVal, nil
	}
	res, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal, err
	}
	return res, nil
}

// ParseInt64 将字符串转为 int64，空值返回默认值
func ParseInt64(val string, defaultVal int64) (int64, error) {
	if val == "" {
		return defaultVal, nil
	}
	res, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return defaultVal, err
	}
	return res, nil
}
