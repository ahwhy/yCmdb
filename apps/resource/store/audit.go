package store

import "context"

// actorKey 用于在 context 中传递操作人(审计字段 create_by/update_by/detete_by)。
type actorKey struct{}

// DefaultActor 无法获取操作人时使用的默认值。
const DefaultActor = "system"

// WithActor 把操作人写入 context。REST 层从 mcenter token 中取用户名,
// 同步任务使用 "task:<task_id>", 便于通过链路追查数据变更来源。
func WithActor(ctx context.Context, actor string) context.Context {
	if actor == "" {
		actor = DefaultActor
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFromContext 从 context 中读取操作人, 未设置时返回 DefaultActor。
func ActorFromContext(ctx context.Context) string {
	if ctx != nil {
		if v, ok := ctx.Value(actorKey{}).(string); ok && v != "" {
			return v
		}
	}
	return DefaultActor
}
