package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrDictTypeDuplicate 字典类型已存在
	ErrDictTypeDuplicate = errors.New("字典类型已存在")

	// ErrDictTypeHasData 字典类型已分配字典数据,不允许删除
	ErrDictTypeHasData = errors.New("字典类型已分配字典数据,不允许删除")

	// ErrDictTypeNotFound 字典类型不存在
	ErrDictTypeNotFound = errors.New("字典类型不存在")

	// ErrDictDataNotFound 字典数据不存在
	ErrDictDataNotFound = errors.New("字典数据不存在")
)

// dictCachePrefix 字典缓存键前缀，完整键形如 sys_dict:sys_user_sex
const dictCachePrefix = "sys_dict:"

// exportPageSize 导出时一次性取回全部数据所用的分页大小
// 导出接口不分页，用 int 上限作为 Limit 让数据库返回全部匹配行
const exportPageSize = math.MaxInt32

// DictService 数据字典业务服务
type DictService struct {
	typeRepo *repository.DictTypeRepo
	dataRepo *repository.DictDataRepo
	client   *goredis.Client
	cacheMu  sync.RWMutex // 回填期间阻止刷新，避免旧查询覆盖新值
}

// NewDictService 创建数据字典服务
func NewDictService(typeRepo *repository.DictTypeRepo, dataRepo *repository.DictDataRepo, client *goredis.Client) *DictService {
	return &DictService{typeRepo: typeRepo, dataRepo: dataRepo, client: client}
}

// ListDictTypes 分页查询字典类型列表，对标原项目 selectDictTypeList
func (s *DictService) ListDictTypes(page, pageSize int, filter repository.DictTypeFilter) (*response.PageResult, error) {
	list, total, err := s.typeRepo.ListWithPage(page, pageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询字典类型列表失败: %w", err)
	}
	return response.Page(total, list), nil
}

// GetAllDictTypes 返回所有字典类型（用于下拉选项），对标原项目 selectDictTypeAll
func (s *DictService) GetAllDictTypes() ([]model.SysDictType, error) {
	list, err := s.typeRepo.ListAll()
	if err != nil {
		return nil, fmt.Errorf("查询字典类型列表失败: %w", err)
	}
	return list, nil
}

// ExportDictTypes 导出用，按筛选条件一次性返回全部字典类型
func (s *DictService) ExportDictTypes(filter repository.DictTypeFilter) ([]model.SysDictType, error) {
	list, _, err := s.typeRepo.ListWithPage(1, exportPageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询字典类型列表失败: %w", err)
	}
	return list, nil
}

// GetDictType 查询字典类型详情，对标原项目 selectDictTypeById
func (s *DictService) GetDictType(dictID int64) (*model.SysDictType, error) {
	dictType, err := s.typeRepo.GetByID(dictID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDictTypeNotFound
		}
		return nil, fmt.Errorf("查询字典类型失败: %w", err)
	}
	return dictType, nil
}

// dictForUpdate 在当前事务内锁定查询结果，每次查询单独构造条件
func dictForUpdate(tx *gorm.DB) *gorm.DB {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Session(&gorm.Session{})
}

// checkDictTypeUnique 排除当前记录，查询异常时终止写入
func checkDictTypeUnique(repo *repository.DictTypeRepo, name string, dictID int64) error {
	existing, err := repo.GetByType(name)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("校验字典类型失败: %w", err)
	}
	if existing.DictID != dictID {
		return ErrDictTypeDuplicate
	}
	return nil
}

// CreateDictType 新增字典类型，对标原项目 insertDictType
func (s *DictService) CreateDictType(c *gin.Context, body *model.CreateDictTypeBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 唯一性校验：dict_type 在表中唯一
	if err := checkDictTypeUnique(s.typeRepo, body.DictType, 0); err != nil {
		return err
	}

	status := body.Status
	if status == "" {
		status = "0"
	}

	dictType := model.SysDictType{
		DictName: body.DictName,
		DictType: body.DictType,
		Status:   status,
		CreateBy: loginUser.UserName,
		Remark:   body.Remark,
	}

	if err := s.typeRepo.Insert(&dictType); err != nil {
		return fmt.Errorf("新增字典类型失败: %w", err)
	}
	return nil
}

// UpdateDictType 编辑字典类型，对标原项目 updateDictType
// 字典类型改名时，事务内同步迁移 sys_dict_data.dict_type，成功后刷新新旧两个缓存键
func (s *DictService) UpdateDictType(c *gin.Context, body *model.UpdateDictTypeBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	// 先锁定类型，避免并发改名时按过期的类型名迁移数据
	var oldType string
	err = s.typeRepo.DB().Transaction(func(tx *gorm.DB) error {
		dictType, err := s.typeRepo.WithDB(dictForUpdate(tx)).GetByID(body.DictID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictTypeNotFound
		}
		if err != nil {
			return fmt.Errorf("查询字典类型失败: %w", err)
		}
		oldType = dictType.DictType
		typeRepo := s.typeRepo.WithDB(tx)
		if oldType != body.DictType {
			if err := checkDictTypeUnique(typeRepo, body.DictType, body.DictID); err != nil {
				return err
			}
			if err := s.dataRepo.WithDB(tx).UpdateType(oldType, body.DictType); err != nil {
				return fmt.Errorf("同步字典数据类型失败: %w", err)
			}
		}
		dictType.DictName = body.DictName
		dictType.DictType = body.DictType
		dictType.UpdateBy = loginUser.UserName
		if body.Status != "" {
			dictType.Status = body.Status
		}
		if body.Remark != nil {
			dictType.Remark = body.Remark
		}
		if err := typeRepo.Update(dictType); err != nil {
			return fmt.Errorf("更新字典类型失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 类型改名后旧键残留会返回过期数据，先删旧键再按新类型刷新
	if oldType != body.DictType {
		s.deleteTypeCache(oldType)
	}
	s.refreshTypeCache(body.DictType)
	return nil
}

// DeleteDictTypes 物理删除字典类型，对标原项目 deleteDictTypeByIds
// 先整体检查再统一删除，避免批量删除时部分成功
func (s *DictService) DeleteDictTypes(dictIDs []int64) error {
	// 按主键顺序锁定所有目标后再统计，避免批量删除期间插入数据
	names := make([]string, 0, len(dictIDs))
	err := s.typeRepo.DB().Transaction(func(tx *gorm.DB) error {
		typeRepo := s.typeRepo.WithDB(dictForUpdate(tx))
		for _, dictID := range slices.Sorted(slices.Values(dictIDs)) {
			dictType, err := typeRepo.GetByID(dictID)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrDictTypeNotFound
			}
			if err != nil {
				return fmt.Errorf("查询字典类型 %d 失败: %w", dictID, err)
			}
			names = append(names, dictType.DictType)
		}
		dataRepo := s.dataRepo.WithDB(tx)
		for _, name := range names {
			count, err := dataRepo.CountByType(name)
			if err != nil {
				return fmt.Errorf("统计字典类型 %s 数据失败: %w", name, err)
			}
			if count > 0 {
				return ErrDictTypeHasData
			}
		}
		if err := s.typeRepo.WithDB(tx).DeleteByIDs(dictIDs); err != nil {
			return fmt.Errorf("删除字典类型失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	for _, name := range names {
		s.deleteTypeCache(name)
	}
	return nil
}

// ListDictData 分页查询字典数据列表，对标原项目 selectDictDataList
func (s *DictService) ListDictData(page, pageSize int, filter repository.DictDataFilter) (*response.PageResult, error) {
	list, total, err := s.dataRepo.ListWithPage(page, pageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询字典数据列表失败: %w", err)
	}
	return response.Page(total, list), nil
}

// ExportDictData 导出用，按筛选条件一次性返回全部字典数据
func (s *DictService) ExportDictData(filter repository.DictDataFilter) ([]model.SysDictData, error) {
	list, _, err := s.dataRepo.ListWithPage(1, exportPageSize, filter)
	if err != nil {
		return nil, fmt.Errorf("查询字典数据列表失败: %w", err)
	}
	return list, nil
}

// GetDictData 查询字典数据详情，对标原项目 selectDictDataById
func (s *DictService) GetDictData(dictCode int64) (*model.SysDictData, error) {
	return getDictData(s.dataRepo, dictCode)
}

// getDictData 详情、编辑和删除统一处理已失效的字典编码
func getDictData(repo *repository.DictDataRepo, dictCode int64) (*model.SysDictData, error) {
	data, err := repo.GetByID(dictCode)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDictDataNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询字典数据失败: %w", err)
	}
	return data, nil
}

// GetDictDataByType 按字典类型查询启用的字典数据，对标原项目 selectDictDataByType
// 优先读 Redis 缓存 sys_dict:<dictType>，未命中回源数据库（仅启用项）并写缓存
// 缓存不可用时降级为直接查库，不影响业务
func (s *DictService) GetDictDataByType(dictType string) ([]model.SysDictData, error) {
	if cached, ok := s.getTypeCache(dictType); ok {
		return cached, nil
	}

	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	return s.loadTypeCache(dictType)
}

// loadTypeCache 从数据库加载启用项并回填缓存
func (s *DictService) loadTypeCache(dictType string) ([]model.SysDictData, error) {
	list, err := s.dataRepo.ListByType(dictType)
	if err != nil {
		return nil, fmt.Errorf("查询字典数据失败: %w", err)
	}
	if list == nil {
		list = []model.SysDictData{}
	}
	// 空结果不写缓存：避免为不存在的字典类型凭空创建缓存键
	if len(list) > 0 && list[0].DictType == dictType {
		s.setTypeCache(dictType, list)
	}
	return list, nil
}

// lockDictType 数据写入和类型改名、删除共用同一把行锁，防止旧页面提交已失效的类型
func (s *DictService) lockDictType(tx *gorm.DB, name string) (string, error) {
	dictType, err := s.typeRepo.WithDB(dictForUpdate(tx)).GetByType(name)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrDictTypeNotFound
	}
	if err != nil {
		return "", fmt.Errorf("查询字典类型失败: %w", err)
	}
	// 数据库可能忽略大小写，写入和刷新缓存时统一使用表中的类型名
	return dictType.DictType, nil
}

// CreateDictData 新增字典数据，对标原项目 insertDictData
func (s *DictService) CreateDictData(c *gin.Context, body *model.CreateDictDataBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	status := body.Status
	if status == "" {
		status = "0"
	}
	isDefault := body.IsDefault
	if isDefault == "" {
		isDefault = "N"
	}

	data := model.SysDictData{
		DictSort:  body.DictSort,
		DictLabel: body.DictLabel,
		DictValue: body.DictValue,
		CssClass:  body.CssClass,
		ListClass: body.ListClass,
		IsDefault: isDefault,
		Status:    status,
		CreateBy:  loginUser.UserName,
		Remark:    body.Remark,
	}

	err = s.typeRepo.DB().Transaction(func(tx *gorm.DB) error {
		name, err := s.lockDictType(tx, body.DictType)
		if err != nil {
			return err
		}
		data.DictType = name
		if err := s.dataRepo.WithDB(tx).Insert(&data); err != nil {
			return fmt.Errorf("新增字典数据失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.refreshTypeCache(data.DictType)
	return nil
}

// UpdateDictData 编辑字典数据，对标原项目 updateDictData
// 字典类型被改到另一个类型时，新旧两个缓存键都要刷新
func (s *DictService) UpdateDictData(c *gin.Context, body *model.UpdateDictDataBody) error {
	loginUser, err := getLoginUser(c)
	if err != nil {
		return err
	}

	var oldType, newType string
	err = s.typeRepo.DB().Transaction(func(tx *gorm.DB) error {
		name, err := s.lockDictType(tx, body.DictType)
		if err != nil {
			return err
		}
		data, err := getDictData(s.dataRepo.WithDB(dictForUpdate(tx)), body.DictCode)
		if err != nil {
			return err
		}
		oldType, newType = data.DictType, name
		data.DictType = name
		data.DictSort = body.DictSort
		data.DictLabel = body.DictLabel
		data.DictValue = body.DictValue
		data.UpdateBy = loginUser.UserName
		// 对标原项目的动态更新，未提交的可选字段沿用原值，空字符串可清空样式和备注
		if body.CssClass != nil {
			data.CssClass = body.CssClass
		}
		if body.ListClass != nil {
			data.ListClass = body.ListClass
		}
		if body.IsDefault != "" {
			data.IsDefault = body.IsDefault
		}
		if body.Status != "" {
			data.Status = body.Status
		}
		if body.Remark != nil {
			data.Remark = body.Remark
		}
		if err := s.dataRepo.WithDB(tx).Update(data); err != nil {
			return fmt.Errorf("更新字典数据失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.refreshTypeCache(newType)
	if oldType != newType {
		s.refreshTypeCache(oldType)
	}
	return nil
}

// DeleteDictData 物理删除字典数据，对标原项目 deleteDictDataByIds
// 删除前先取得每条数据所属类型，删除成功后统一刷新受影响类型的缓存
func (s *DictService) DeleteDictData(dictCodes []int64) error {
	types := make(map[string]struct{})
	err := s.typeRepo.DB().Transaction(func(tx *gorm.DB) error {
		dataRepo := s.dataRepo.WithDB(dictForUpdate(tx))
		for _, dictCode := range slices.Sorted(slices.Values(dictCodes)) {
			data, err := getDictData(dataRepo, dictCode)
			if err != nil {
				return err
			}
			types[data.DictType] = struct{}{}
		}
		if err := s.dataRepo.WithDB(tx).DeleteByIDs(dictCodes); err != nil {
			return fmt.Errorf("删除字典数据失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	for dictType := range types {
		s.refreshTypeCache(dictType)
	}
	return nil
}

// RefreshDictCache 重置字典缓存，对标原项目 resetDictCache
// 先扫描删除所有 sys_dict:* 键，再把全部启用数据按 dictType 分组预热
func (s *DictService) RefreshDictCache() error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.clearDictCache()

	list, err := s.dataRepo.ListAllEnabled()
	if err != nil {
		return fmt.Errorf("查询启用的字典数据失败: %w", err)
	}

	grouped := make(map[string][]model.SysDictData)
	for _, data := range list {
		grouped[data.DictType] = append(grouped[data.DictType], data)
	}
	for dictType, items := range grouped {
		s.setTypeCache(dictType, items)
	}
	return nil
}

// getTypeCache 读取指定类型的字典缓存
// 返回的 bool 表示是否命中；任何缓存异常都按未命中处理并记录日志
func (s *DictService) getTypeCache(dictType string) ([]model.SysDictData, bool) {
	if s.client == nil {
		return nil, false
	}

	key := dictCachePrefix + dictType
	raw, err := s.client.Get(context.Background(), key).Bytes()
	if err != nil {
		// redis.Nil 是正常的缓存未命中，不记录错误
		if !errors.Is(err, goredis.Nil) {
			log.Printf("[ERROR] 读取字典缓存 %s 失败: %v", key, err)
		}
		return nil, false
	}

	var list []model.SysDictData
	if err := json.Unmarshal(raw, &list); err != nil {
		log.Printf("[ERROR] 反序列化字典缓存 %s 失败: %v", key, err)
		return nil, false
	}
	if list == nil {
		list = []model.SysDictData{}
	}
	return list, true
}

// setTypeCache 写入指定类型的字典缓存
// 写操作主动刷新，过期时间用于 Redis 暂时不可用时兜底
// 缓存写入失败只记录日志，不影响主业务
func (s *DictService) setTypeCache(dictType string, list []model.SysDictData) {
	if s.client == nil {
		return
	}

	raw, err := json.Marshal(list)
	if err != nil {
		log.Printf("[ERROR] 序列化字典缓存 %s 失败: %v", dictType, err)
		return
	}
	key := dictCachePrefix + dictType
	if err := s.client.Set(context.Background(), key, raw, time.Hour).Err(); err != nil {
		log.Printf("[ERROR] 写入字典缓存 %s 失败: %v", key, err)
	}
}

// deleteTypeCache 删除指定类型的字典缓存，删除失败只记录日志
func (s *DictService) deleteTypeCache(dictType string) {
	if s.client == nil {
		return
	}

	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.deleteCacheKeys(context.Background(), []string{dictCachePrefix + dictType})
}

// refreshTypeCache 先清除旧值再回填，查询失败或已无启用项时让下次读取重新查库
func (s *DictService) refreshTypeCache(dictType string) {
	if s.client == nil {
		return
	}
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.deleteCacheKeys(context.Background(), []string{dictCachePrefix + dictType})
	if _, err := s.loadTypeCache(dictType); err != nil {
		log.Printf("[ERROR] 刷新字典缓存 %s 时查询数据失败: %v", dictType, err)
	}
}

// clearDictCache 用 SCAN 分批删除所有字典缓存键
// 不用 KEYS 是为了避免大 key 空间下阻塞 Redis
func (s *DictService) clearDictCache() {
	if s.client == nil {
		return
	}

	ctx := context.Background()
	iter := s.client.Scan(ctx, 0, dictCachePrefix+"*", 100).Iterator()
	keys := make([]string, 0, 100)
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
		if len(keys) == cap(keys) {
			s.deleteCacheKeys(ctx, keys)
			keys = keys[:0]
		}
	}
	if err := iter.Err(); err != nil {
		log.Printf("[ERROR] 扫描字典缓存键失败: %v", err)
	}
	s.deleteCacheKeys(ctx, keys)
}

// deleteCacheKeys 批量删除缓存键，空列表直接返回
func (s *DictService) deleteCacheKeys(ctx context.Context, keys []string) {
	if len(keys) == 0 {
		return
	}
	if err := s.client.Del(ctx, keys...).Err(); err != nil {
		log.Printf("[ERROR] 批量删除字典缓存失败: %v", err)
	}
}
