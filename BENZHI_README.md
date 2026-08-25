基于 Go 实现的 ShieldBore 项目，一款泥水平衡盾构运行控制服务，协调环次掘进、泥水压力、设备联锁、管片拼装与恢复证据。

# ShieldBore

ShieldBore 提供面向泥水平衡盾构现场的 HTTP 控制服务和四个运营页面。服务把环次代际、刀盘与推进动作、泥浆流路、掌子面压力、出渣停止、管片锁紧、同步注浆和姿态测量串联到同一个可持久化状态流中。

## 构建

项目依赖已完整保存在 `vendor`，可以离线构建：

```text
go build -mod=vendor ./...
```

## 运行

```text
go run -mod=vendor ./cmd/shieldbore -address 127.0.0.1:21235 -data data -web web
```

启动后访问 `http://127.0.0.1:21235/web/operations.html`。设备、联锁和事件页面使用同一服务的 JSON API 获取实时状态。

## 接口

- `GET /healthz`
- `GET /api/operations`
- `POST /api/operations`
- `GET /api/equipment`
- `GET /api/interlocks`
- `GET /api/incidents`

事件日志写入 `-data` 指定的本地目录，服务恢复时先载入环次所有权和 stroke fencing，再启动运行组件。
