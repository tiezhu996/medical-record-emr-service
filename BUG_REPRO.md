# BUG_REPRO

## Bug 是什么
患者校验返回新错误而不是哨兵错误，errors.Is 失效；业务层包裹错误丢了 %w，错误链断开；查询不到患者返回新错误而不是 ErrNotFound；统计用字符串比较而不是 errors.Is。

## 如何触发
`go test ./...`

## 错误信息
- model.TestValidateSentinels 失败（哨兵错误不命中）。
- service.TestAdmitWrapsValidation / TestGetWrapsNotFound 失败（错误链断开）。
- store.TestGetNotFound 失败（ErrNotFound 不命中）。
- worker.TestRunCountsInvalid 失败（问题条数漏计）。
