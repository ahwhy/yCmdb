package impl

// 旧版 resource 表的 SQL 常量, 供尚未迁移的 host/rds 模块使用。
// 新代码请使用 GORM 模型(resource_meta/resource_spec/...), 迁移完成后删除本文件。

const (
	SQLInsertResource = `INSERT INTO resource (
		id,vendor,region,zone,create_at,expire_at,category,type,instance_id,
		name,description,status,update_at,sync_at,sync_accout,public_ip,
		private_ip,pay_type,describe_hash,resource_hash,secret_id
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`

	SQLUpdateResource = `UPDATE resource SET
		expire_at=?,category=?,type=?,name=?,description=?,
		status=?,update_at=?,sync_at=?,sync_accout=?,
		public_ip=?,private_ip=?,pay_type=?,describe_hash=?,resource_hash=?,
		secret_id=?
	WHERE id = ?`

	SQLQueryResource  = `SELECT * FROM resource`
	SQLDeleteResource = `DELETE FROM resource WHERE id = ?;`
)
