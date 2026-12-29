package store

import (
	"fmt"
	"strings"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SaveResource 在事务中保存资源主数据(meta/spec/cost/status/tag)。
// 已存在则更新，标签采用"先删后插"保证与传入的标签集合一致。
// 审计字段: create_at/create_by 仅在首次插入时写入, update_at/update_by 每次保存更新。
func SaveResource(tx *gorm.DB, res *resource.Resource) error {
	if res == nil {
		return fmt.Errorf("resource is nil")
	}
	if res.Meta == nil || res.Meta.Id == "" {
		return fmt.Errorf("resource meta.id is required")
	}

	meta, spec, cost, status, tags, err := ToRecords(res)
	if err != nil {
		return err
	}

	now := time.Now().UnixMilli()
	actor := ActorFromContext(tx.Statement.Context)
	if res.Meta.CreateAt == 0 {
		res.Meta.CreateAt = now
	}
	if meta.CreateAt == 0 {
		meta.CreateAt = res.Meta.CreateAt
	}
	// 创建人仅首次插入时写入(冲突更新不覆盖 create_by); 更新人/更新时间每次保存更新
	meta.CreateBy = actor
	meta.UpdateBy = actor
	meta.UpdateAt = now
	// 同步回领域对象, 便于接口响应直接返回本次审计信息
	res.Meta.UpdateAt = now
	res.Meta.UpdateBy = actor
	if res.Meta.CreateBy == "" {
		res.Meta.CreateBy = actor
	}

	// resource_meta 的 create_at/create_by 不参与冲突更新, 保留首次创建信息;
	// detete_at/detete_by 参与更新, 重新保存可恢复被软删除的资源。
	if err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"domain", "namespace", "env", "sync_at", "credential_id",
			"serial_number", "usage_mode", "shared_policy",
			"spec_hash", "cost_hash", "status_hash", "tag_hash", "relation_hash", "custom_hash",
			"detete_at", "detete_by", "sync_by", "extra",
			"update_at", "update_by",
		}),
	}).Create(meta).Error; err != nil {
		return fmt.Errorf("save resource meta error, %s", err)
	}
	if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(spec).Error; err != nil {
		return fmt.Errorf("save resource spec error, %s", err)
	}
	if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(cost).Error; err != nil {
		return fmt.Errorf("save resource cost error, %s", err)
	}
	if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(status).Error; err != nil {
		return fmt.Errorf("save resource status error, %s", err)
	}

	if err := tx.Where("resource_id = ?", res.Meta.Id).Delete(&ResourceTag{}).Error; err != nil {
		return fmt.Errorf("delete resource tag error, %s", err)
	}
	if len(tags) > 0 {
		if err := tx.Create(&tags).Error; err != nil {
			return fmt.Errorf("save resource tag error, %s", err)
		}
	}

	// 事务内先失效一次, 保证事务未提交期间的失败回滚也不会留下旧缓存;
	// 调用方在事务提交后会再次调用 InvalidateQueryCache, 关闭"并发读在提交前把旧数据回填进新版本缓存"的窗口。
	InvalidateQueryCache()
	return nil
}

// DeleteResources 软删除资源: 标记 resource_meta.detete_at/detete_by, 子表保留以便审计与恢复。
// 查询(Search/LoadResources)会自动过滤已软删除的数据; 再次 SaveResource 同一 id 会自动恢复。
func DeleteResources(tx *gorm.DB, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	now := time.Now().UnixMilli()
	actor := ActorFromContext(tx.Statement.Context)
	if err := tx.Model(&ResourceMeta{}).
		Where("id IN ? AND detete_at = 0", ids).
		Updates(map[string]interface{}{
			"detete_at": now,
			"detete_by": actor,
			"update_at": now,
			"update_by": actor,
		}).Error; err != nil {
		return fmt.Errorf("delete resource meta error, %s", err)
	}

	InvalidateQueryCache()
	return nil
}

// LoadResources 按 id 批量加载完整资源，返回顺序与 ids 一致，自动过滤已软删除的资源。
func LoadResources(db *gorm.DB, ids []string) ([]*resource.Resource, error) {
	if len(ids) == 0 {
		return []*resource.Resource{}, nil
	}

	if cacheEnabled() {
		key, ver := loadCacheKey(ids)
		if items, ok := getLoadCache(key); ok {
			return items, nil
		}
		items, err := loadResourcesDB(db, ids)
		if err != nil {
			return nil, err
		}
		putLoadCache(key, ver, items)
		return items, nil
	}
	return loadResourcesDB(db, ids)
}

func loadResourcesDB(db *gorm.DB, ids []string) ([]*resource.Resource, error) {
	var metas []ResourceMeta
	if err := db.Where("id IN ? AND detete_at = 0", ids).Find(&metas).Error; err != nil {
		return nil, fmt.Errorf("load resource meta error, %s", err)
	}
	var specs []ResourceSpec
	if err := db.Where("resource_id IN ?", ids).Find(&specs).Error; err != nil {
		return nil, fmt.Errorf("load resource spec error, %s", err)
	}
	var costs []ResourceCost
	if err := db.Where("resource_id IN ?", ids).Find(&costs).Error; err != nil {
		return nil, fmt.Errorf("load resource cost error, %s", err)
	}
	var statuses []ResourceStatus
	if err := db.Where("resource_id IN ?", ids).Find(&statuses).Error; err != nil {
		return nil, fmt.Errorf("load resource status error, %s", err)
	}
	var tags []ResourceTag
	if err := db.Where("resource_id IN ?", ids).Order("weight ASC, id ASC").Find(&tags).Error; err != nil {
		return nil, fmt.Errorf("load resource tag error, %s", err)
	}

	metaMap := make(map[string]*ResourceMeta, len(metas))
	for i := range metas {
		m := metas[i]
		metaMap[m.Id] = &m
	}
	specMap := make(map[string]*ResourceSpec, len(specs))
	for i := range specs {
		sp := specs[i]
		specMap[sp.ResourceId] = &sp
	}
	costMap := make(map[string]*ResourceCost, len(costs))
	for i := range costs {
		c := costs[i]
		costMap[c.ResourceId] = &c
	}
	statusMap := make(map[string]*ResourceStatus, len(statuses))
	for i := range statuses {
		st := statuses[i]
		statusMap[st.ResourceId] = &st
	}
	tagMap := make(map[string][]*ResourceTag, len(ids))
	for i := range tags {
		tg := tags[i]
		tagMap[tg.ResourceId] = append(tagMap[tg.ResourceId], &tg)
	}

	out := make([]*resource.Resource, 0, len(ids))
	for _, id := range ids {
		meta, ok := metaMap[id]
		if !ok {
			continue
		}
		out = append(out, FromRecords(meta, specMap[id], costMap[id], statusMap[id], tagMap[id]))
	}
	return out, nil
}

// ApplyFilters 为资源检索构造过滤条件，查询主表别名固定为 m/spsc/st。
func ApplyFilters(db *gorm.DB, req *resource.SearchRequest) *gorm.DB {
	query := db.Table("resource_meta m").
		Joins("LEFT JOIN resource_spec spsc ON spsc.resource_id = m.id").
		Joins("LEFT JOIN resource_status st ON st.resource_id = m.id").
		Where("m.detete_at = 0")

	if req == nil {
		return query
	}

	if req.Domain != "" {
		query = query.Where("m.domain = ?", req.Domain)
	}
	if req.Namespace != "" {
		query = query.Where("m.namespace = ?", req.Namespace)
	}
	if req.Env != "" {
		query = query.Where("m.env = ?", req.Env)
	}
	if req.UsageMode != nil {
		query = query.Where("m.usage_mode = ?", int32(*req.UsageMode))
	}
	if req.Vendor != nil {
		query = query.Where("spsc.vendor = ?", int32(*req.Vendor))
	}
	if req.Owner != "" {
		query = query.Where("spsc.owner = ?", req.Owner)
	}
	if req.Type != nil {
		query = query.Where("spsc.resource_type = ?", int32(*req.Type))
	}
	if req.Status != "" {
		query = query.Where("st.phase = ?", req.Status)
	}

	// 标签过滤使用 EXISTS 子查询，避免 JOIN 导致结果重复
	for i := range req.Tags {
		selector := req.Tags[i]
		if selector == nil || selector.Key == "" {
			continue
		}
		sub := db.Table("resource_tag t").Select("1").Where("t.resource_id = m.id")
		sub = sub.Where("t.t_key LIKE ?", strings.ReplaceAll(selector.Key, ".*", "%"))

		conditions := []string{}
		args := []interface{}{}
		op := normalizeOperator(selector.Opertor)
		for _, v := range selector.Values {
			conditions = append(conditions, fmt.Sprintf("t.t_value %s ?", op))
			args = append(args, strings.ReplaceAll(v, ".*", "%"))
		}
		if len(conditions) > 0 {
			relationship := " OR "
			if op == "NOT LIKE" || op == "!=" {
				relationship = " AND "
			}
			sub = sub.Where(fmt.Sprintf("( %s )", strings.Join(conditions, relationship)), args...)
		}
		query = query.Where("EXISTS (?)", sub)
	}

	if req.Keywords != "" {
		like := "%" + req.Keywords + "%"
		query = query.Where("(spsc.name LIKE ? OR m.id = ? OR st.private_ip LIKE ? OR st.public_ip LIKE ?)",
			like,
			req.Keywords,
			req.Keywords+"%",
			req.Keywords+"%",
		)
	}

	return query
}

func normalizeOperator(op string) string {
	switch strings.ToUpper(strings.TrimSpace(op)) {
	case "LIKE", "=~":
		return "LIKE"
	case "NOT LIKE", "!~":
		return "NOT LIKE"
	case "!=":
		return "!="
	default:
		return "="
	}
}

// Search 执行资源检索：先统计总数，再取当前页 id，最后批量加载详情。
// 开启缓存时按请求内容缓存结果, 写入操作会自动使缓存失效。
func Search(db *gorm.DB, req *resource.SearchRequest) (*resource.ResourceSet, error) {
	if req == nil {
		req = resource.NewSearchRequest()
	}

	if cacheEnabled() {
		key, ver := searchCacheKey(req)
		if set, ok := getSearchCache(key); ok {
			return set, nil
		}
		set, err := searchDB(db, req)
		if err != nil {
			return nil, err
		}
		putSearchCache(key, ver, set)
		return set, nil
	}
	return searchDB(db, req)
}

func searchDB(db *gorm.DB, req *resource.SearchRequest) (*resource.ResourceSet, error) {
	set := resource.NewResourceSet()

	var total int64
	if err := ApplyFilters(db, req).Select("COUNT(DISTINCT m.id)").Scan(&total).Error; err != nil {
		return nil, fmt.Errorf("count resource error, %s", err)
	}
	set.Total = total
	if total == 0 {
		return set, nil
	}

	type idRow struct {
		Id string `gorm:"column:id"`
	}
	var rows []idRow
	// PageSizeValue/PageOffset 已做默认值、上限与溢出保护
	pageSize := req.PageSizeValue()
	offset := req.PageOffset()
	query := ApplyFilters(db, req).
		Select("m.id AS id").
		Order("m.create_at DESC, m.id DESC").
		Offset(int(offset)).
		Limit(int(pageSize))
	if err := query.Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("query resource ids error, %s", err)
	}
	if len(rows) == 0 {
		return set, nil
	}

	ids := make([]string, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].Id)
	}
	resources, err := LoadResources(db, ids)
	if err != nil {
		return nil, err
	}
	for i := range resources {
		// with_tags 为 false 时裁剪资源标签, 避免列表响应携带大量标签
		if !req.WithTags && resources[i].Spec != nil {
			resources[i].Spec.Tags = nil
		}
		set.Add(resources[i])
	}
	return set, nil
}
