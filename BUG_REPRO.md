# BUG_REPRO

## Bug 是什么
患者校验丢失姓名检查、年龄上限放宽到 200；查询未命中返回 nil 错误；入院流程跳过校验；统计把校验通过误判为问题。

## 如何触发
`go test ./...`

## 错误信息
- model.TestValidateSentinels 失败（缺失姓名、超龄未拦）。
- store.TestGetNotFound 失败（未命中无错误）。
- service.TestAdmitWrapsValidation 失败（未校验）。
- worker.TestRunCountsInvalid 失败（把通过计为问题）。
