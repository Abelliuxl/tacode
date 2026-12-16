# Tacode Agent Notes

## 打包与安装约定

- 每次执行打包（`./scripts/build.sh`）时，必须同步将最新的 `dist/Tacode.app` 复制并替换到 `/Applications/Tacode.app`（`scripts/build.sh` 已内置此步骤并校验签名）。
- 修改代码后如需要打包验证，直接运行：

```sh
./scripts/build.sh
```

## 测试与检查

```sh
source scripts/go-env.sh
"$GO" test -trimpath ./...
"$GO" vet -trimpath ./...
```

## code-records 记录约定

- 本项目的开发记录维护在 `/Users/liuxiaoliang/Workplace/code-records/Projects/tacode/Records.md`（同步仓库：`Abelliuxl/code-records`）。
- **读前同步**：读取或续写记录前，先运行 `/Users/liuxiaoliang/Workplace/code-records/scripts/sync.sh status`，落后于远端时先执行 `pull`。
- **完工必记**：每次完成开发、重构、打包发布等任务后，在 `Projects/tacode/Records.md` 的“编辑记录”顶部追加本次变更（包含目标、修改、原因、验证方式、代码仓 commit 短哈希与后续事项），并执行 `/Users/liuxiaoliang/Workplace/code-records/scripts/sync.sh push "code-records: tacode <简述>"` 同步推送到远端。
