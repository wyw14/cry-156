基于 Go 实现的 AeroDeice 项目，一款机场机坪除冰联控服务，协调机位、喷车、液体、气象、保持时间与放行许可。

## 构建

项目固定使用 Go 1.26.2，并将直接依赖完整保存在 vendor 中。离线构建命令：

```sh
go build -mod=vendor ./...
```

## 运行

```sh
go run ./cmd/aerodeice -addr 127.0.0.1:21256
```

服务启动后可访问 `/web/bays.html`、`/web/spray.html`、`/web/holdover.html` 和 `/web/incidents.html`。运行数据默认写入 `data`，液体兼容表默认读取 `config/fluid-compatibility.json`。
