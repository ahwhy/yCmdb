package store

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/ahwhy/yCmdb/apps/resource"
	"github.com/ahwhy/yCmdb/utils"
)

// ResourceMeta 对应 resource_meta 表
type ResourceMeta struct {
	Id           string `gorm:"column:id;primaryKey"`
	Domain       string `gorm:"column:domain"`
	Namespace    string `gorm:"column:namespace"`
	Env          string `gorm:"column:env"`
	SyncAt       int64  `gorm:"column:sync_at"`
	CredentialId string `gorm:"column:credential_id"`
	CreateAt     int64  `gorm:"column:create_at"`
	SerialNumber string `gorm:"column:serial_number"`
	UsageMode    int32  `gorm:"column:usage_mode"`
	SharedPolicy string `gorm:"column:shared_policy"`
	SpecHash     string `gorm:"column:spec_hash"`
	CostHash     string `gorm:"column:cost_hash"`
	StatusHash   string `gorm:"column:status_hash"`
	TagHash      string `gorm:"column:tag_hash"`
	RelationHash string `gorm:"column:relation_hash"`
	CustomHash   string `gorm:"column:custom_hash"`
	DeteteAt     int64  `gorm:"column:detete_at"`
	DeteteBy     string `gorm:"column:detete_by"`
	SyncBy       string `gorm:"column:sync_by"`
	UpdateAt     int64  `gorm:"column:update_at"`
	CreateBy     string `gorm:"column:create_by"`
	UpdateBy     string `gorm:"column:update_by"`
	Extra        string `gorm:"column:extra"`
}

func (ResourceMeta) TableName() string { return "resource_meta" }

// ResourceSpec 对应 resource_spec 表
type ResourceSpec struct {
	ResourceId        string `gorm:"column:resource_id;primaryKey"`
	Vendor            int32  `gorm:"column:vendor"`
	ResourceType      int32  `gorm:"column:resource_type"`
	Region            string `gorm:"column:region"`
	Zone              string `gorm:"column:zone"`
	Owner             string `gorm:"column:owner"`
	Name              string `gorm:"column:name"`
	Category          string `gorm:"column:category"`
	Type              string `gorm:"column:type"`
	Description       string `gorm:"column:description"`
	ExpireAt          int64  `gorm:"column:expire_at"`
	UpdateAt          int64  `gorm:"column:update_at"`
	ReleaseProtection bool   `gorm:"column:release_protection"`
	Cpu               int32  `gorm:"column:cpu"`
	Gpu               int32  `gorm:"column:gpu"`
	Memory            int32  `gorm:"column:memory"`
	Storage           int32  `gorm:"column:storage"`
	BandWidth         int32  `gorm:"column:band_width"`
	Extra             string `gorm:"column:extra"`
}

func (ResourceSpec) TableName() string { return "resource_spec" }

// ResourceCost 对应 resource_cost 表
type ResourceCost struct {
	ResourceId    string  `gorm:"column:resource_id;primaryKey"`
	PayMode       int32   `gorm:"column:pay_mode"`
	PayModeDetail string  `gorm:"column:pay_mode_detail"`
	SalePrice     float64 `gorm:"column:sale_price"`
	RealCost      float64 `gorm:"column:real_cost"`
	Policy        float64 `gorm:"column:policy"`
	UnitPrice     float64 `gorm:"column:unit_price"`
}

func (ResourceCost) TableName() string { return "resource_cost" }

// ResourceStatus 对应 resource_status 表
type ResourceStatus struct {
	ResourceId string `gorm:"column:resource_id;primaryKey"`
	Phase      string `gorm:"column:phase"`
	Describe   string `gorm:"column:describe"`
	LockMode   string `gorm:"column:lock_mode"`
	LockReason string `gorm:"column:lock_reason"`
	PublicIp   string `gorm:"column:public_ip"`
	PrivateIp  string `gorm:"column:private_ip"`
}

func (ResourceStatus) TableName() string { return "resource_status" }

// ResourceTag 对应 resource_tag 表
type ResourceTag struct {
	Id          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Type        int32  `gorm:"column:type"`
	TKey        string `gorm:"column:t_key"`
	TValue      string `gorm:"column:t_value"`
	Description string `gorm:"column:description"`
	ResourceId  string `gorm:"column:resource_id"`
	Weight      int64  `gorm:"column:weight"`
	CreateAt    int64  `gorm:"column:create_at"`
}

func (ResourceTag) TableName() string { return "resource_tag" }

func marshalString(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalString(s string, v interface{}) error {
	if s == "" {
		return nil
	}
	return json.Unmarshal([]byte(s), v)
}

// ToRecords 把领域对象转换为各张表的记录
func ToRecords(res *resource.Resource) (*ResourceMeta, *ResourceSpec, *ResourceCost, *ResourceStatus, []*ResourceTag, error) {
	if res == nil || res.Meta == nil {
		res.Meta = &resource.Meta{}
	}
	if res.Spec == nil {
		res.Spec = &resource.Spec{}
	}
	if res.Cost == nil {
		res.Cost = &resource.Cost{}
	}
	if res.Status == nil {
		res.Status = &resource.Status{}
	}

	// 重新计算内容 hash，保证 hash 始终与当前内容一致
	if res.ContentHash == nil {
		res.ContentHash = &resource.ContentHash{}
	}
	res.ContentHash.SpecHash = res.Spec.Hash()
	res.ContentHash.CostHash = utils.Hash(res.Cost)
	res.ContentHash.StatusHash = utils.Hash(res.Status)
	res.ContentHash.TagHash = utils.Hash(res.Spec.Tags)

	sharedPolicy, err := marshalString(res.Meta.SharedPolicy)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	extra, err := marshalString(res.Meta.Extra)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	specExtra, err := marshalString(res.Spec.Extra)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	meta := &ResourceMeta{
		Id:           res.Meta.Id,
		Domain:       res.Meta.Domain,
		Namespace:    res.Meta.Namespace,
		Env:          res.Meta.Env,
		SyncAt:       res.Meta.SyncAt,
		CredentialId: res.Meta.CredentialId,
		CreateAt:     res.Meta.CreateAt,
		SerialNumber: res.Meta.SerialNumber,
		UsageMode:    int32(res.Meta.UsageMode),
		SharedPolicy: sharedPolicy,
		SpecHash:     res.ContentHash.SpecHash,
		CostHash:     res.ContentHash.CostHash,
		StatusHash:   res.ContentHash.StatusHash,
		TagHash:      res.ContentHash.TagHash,
		RelationHash: res.ContentHash.RelationHash,
		CustomHash:   res.ContentHash.CustomHash,
		DeteteAt:     res.Meta.DeteteAt,
		DeteteBy:     res.Meta.DeteteBy,
		SyncBy:       res.Meta.SyncBy,
		CreateBy:     res.Meta.CreateBy,
		UpdateAt:     res.Meta.UpdateAt,
		UpdateBy:     res.Meta.UpdateBy,
		Extra:        extra,
	}

	spec := &ResourceSpec{
		ResourceId:        res.Meta.Id,
		Vendor:            int32(res.Spec.Vendor),
		ResourceType:      int32(res.Spec.ResourceType),
		Region:            res.Spec.Region,
		Zone:              res.Spec.Zone,
		Owner:             res.Spec.Owner,
		Name:              res.Spec.Name,
		Category:          res.Spec.Category,
		Type:              res.Spec.Type,
		Description:       res.Spec.Description,
		ExpireAt:          res.Spec.ExpireAt,
		UpdateAt:          res.Spec.UpdateAt,
		ReleaseProtection: res.Spec.GetReleaseProtection(),
		Cpu:               res.Spec.Cpu,
		Gpu:               res.Spec.Gpu,
		Memory:            res.Spec.Memory,
		Storage:           res.Spec.Storage,
		BandWidth:         res.Spec.BandWidth,
		Extra:             specExtra,
	}

	cost := &ResourceCost{
		ResourceId:    res.Meta.Id,
		PayMode:       int32(res.Cost.PayMode),
		PayModeDetail: res.Cost.PayModeDetail,
		SalePrice:     res.Cost.SalePrice,
		RealCost:      res.Cost.RealCost,
		Policy:        res.Cost.Policy,
		UnitPrice:     res.Cost.UnitPrice,
	}

	status := &ResourceStatus{
		ResourceId: res.Meta.Id,
		Phase:      res.Status.Phase,
		Describe:   res.Status.Describe,
		LockMode:   res.Status.LockMode,
		LockReason: res.Status.LockReason,
		PublicIp:   strings.Join(res.Status.PublicAddress, ","),
		PrivateIp:  strings.Join(res.Status.PrivateAddress, ","),
	}

	now := time.Now().UnixMilli()
	tags := make([]*ResourceTag, 0, len(res.Spec.Tags))
	seen := map[string]bool{}
	for i := range res.Spec.Tags {
		t := res.Spec.Tags[i]
		if t == nil || t.Key == "" {
			continue
		}
		uniqKey := t.Key + "\x00" + t.Value
		if seen[uniqKey] {
			continue
		}
		seen[uniqKey] = true
		weight := t.Weight
		if weight == 0 {
			weight = 1
		}
		createAt := t.UpdateAt
		if createAt == 0 {
			createAt = now
		}
		tags = append(tags, &ResourceTag{
			Type:        int32(t.Purpose),
			TKey:        t.Key,
			TValue:      t.Value,
			Description: t.Describe,
			ResourceId:  res.Meta.Id,
			Weight:      weight,
			CreateAt:    createAt,
		})
	}

	return meta, spec, cost, status, tags, nil
}

// FromRecords 把各张表的记录组装成领域对象
func FromRecords(meta *ResourceMeta, spec *ResourceSpec, cost *ResourceCost, status *ResourceStatus, tags []*ResourceTag) *resource.Resource {
	if meta == nil {
		return nil
	}
	res := resource.NewDefaultResource(resource.TYPE_OTHER)
	res.Meta = &resource.Meta{
		Id:           meta.Id,
		Domain:       meta.Domain,
		Namespace:    meta.Namespace,
		Env:          meta.Env,
		SyncAt:       meta.SyncAt,
		CredentialId: meta.CredentialId,
		CreateAt:     meta.CreateAt,
		SerialNumber: meta.SerialNumber,
		UsageMode:    resource.USAGE_MODE(meta.UsageMode),
		DeteteAt:     meta.DeteteAt,
		DeteteBy:     meta.DeteteBy,
		SyncBy:       meta.SyncBy,
		UpdateAt:     meta.UpdateAt,
		CreateBy:     meta.CreateBy,
		UpdateBy:     meta.UpdateBy,
	}
	_ = unmarshalString(meta.SharedPolicy, &res.Meta.SharedPolicy)
	_ = unmarshalString(meta.Extra, &res.Meta.Extra)

	res.ContentHash = &resource.ContentHash{
		SpecHash:     meta.SpecHash,
		CostHash:     meta.CostHash,
		StatusHash:   meta.StatusHash,
		TagHash:      meta.TagHash,
		RelationHash: meta.RelationHash,
		CustomHash:   meta.CustomHash,
	}

	if spec != nil {
		res.Spec = &resource.Spec{
			Vendor:            resource.VENDOR(spec.Vendor),
			ResourceType:      resource.TYPE(spec.ResourceType),
			Region:            spec.Region,
			Zone:              spec.Zone,
			Owner:             spec.Owner,
			Name:              spec.Name,
			Category:          spec.Category,
			Type:              spec.Type,
			Description:       spec.Description,
			ExpireAt:          spec.ExpireAt,
			UpdateAt:          spec.UpdateAt,
			ReleaseProtection: &spec.ReleaseProtection,
			Cpu:               spec.Cpu,
			Gpu:               spec.Gpu,
			Memory:            spec.Memory,
			Storage:           spec.Storage,
			BandWidth:         spec.BandWidth,
			Tags:              []*resource.Tag{},
		}
		_ = unmarshalString(spec.Extra, &res.Spec.Extra)
	}

	if cost != nil {
		res.Cost = &resource.Cost{
			PayMode:       resource.PAY_MODE(cost.PayMode),
			PayModeDetail: cost.PayModeDetail,
			SalePrice:     cost.SalePrice,
			RealCost:      cost.RealCost,
			Policy:        cost.Policy,
			UnitPrice:     cost.UnitPrice,
		}
	}

	if status != nil {
		res.Status = &resource.Status{
			Phase:      status.Phase,
			Describe:   status.Describe,
			LockMode:   status.LockMode,
			LockReason: status.LockReason,
		}
		if status.PublicIp != "" {
			res.Status.PublicAddress = strings.Split(status.PublicIp, ",")
		}
		if status.PrivateIp != "" {
			res.Status.PrivateAddress = strings.Split(status.PrivateIp, ",")
		}
	}

	for i := range tags {
		t := tags[i]
		res.Spec.Tags = append(res.Spec.Tags, &resource.Tag{
			Purpose:  resource.TAG_PURPOSE(t.Type),
			Key:      t.TKey,
			Value:    t.TValue,
			Describe: t.Description,
			Weight:   t.Weight,
			UpdateAt: t.CreateAt,
		})
	}

	return res
}
