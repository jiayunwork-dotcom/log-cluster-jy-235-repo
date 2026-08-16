# log-cluster 示例

`app.log` 是一段混合日志，含高频重复模板与少量低频异常。

## 运行

```bash
# 从文件聚类（默认 k=2，出现<=2 次的模板标记为异常）
go run . example/app.log

# 从标准输入管道
cat example/app.log | go run .

# 只看前 3 个模板
go run . -top 3 example/app.log

# 更严格：出现<=1 次才算异常
go run . -k 1 example/app.log
```

## 期望行为

高频模板（GET /api/v1/user、connection from、cache、request、user logged in）会排在前面并带出现次数；
低频且疑似异常的模板（`PANIC: ...`、`disk write failed errno=5` 出现 2 次）会带 `[ANOMALY]` 标记。
