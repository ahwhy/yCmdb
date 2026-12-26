package page

import "github.com/infraboard/mcube/http/request"

// PageRequest 直接复用 http/request 中生成的类型。
// mcube 原始代码在 http/request 与 pb/page 中各自生成了一份 pb/page/page.proto,
// 同时被链接时会在 protobuf 全局注册表中重复注册同名 file/message 导致启动 panic。
// 这里改为类型别名, 保留 pb/page.PageRequest 的用法且只注册一次。
type PageRequest = request.PageRequest
