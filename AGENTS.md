# Project Rules

- 后端 Go module 位于仓库根目录，前端位于 `smart-supply-chain-ui/`；完整运行环境由根目录 `compose.full.yml` 构建。
- 修改路由、权限或 Swagger 注解后，执行 `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/server/main.go`，并运行 `go test -count=1 ./cmd/server`。
- 默认 `go test ./...` 不依赖本地数据库；真实 MariaDB 集成测试使用 `go test -tags=integration ./internal/repository -run TestList`，运行前需准备 `config/config.yaml`。
- 前端改动后运行 `cd smart-supply-chain-ui && npm test` 和 `npm run build`。
- SQL 初始化脚本必须使用 `NNN_*.sql` 命名；`internal/database/seed.go` 按文件名排序执行，不要在代码或文档中另建固定脚本顺序。
- `media/promo` 仅保留轻量源码；`out/`、`node_modules/`、`public/audio/bgm.wav` 和 `public/audio/voice-mix.wav` 不入库。成片和质检证据发布到 GitHub Releases。
- 开发约束以 `README.md` 的“开发约定”和“测试”章节为准。
