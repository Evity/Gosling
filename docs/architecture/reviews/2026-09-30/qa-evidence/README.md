# QA 证据使用说明

HEAD：`a16e4fee52cf44cf6a974e605e68f47c8f98249b`。
源快照 SHA-256：`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`。
diff SHA-256：`05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`。

文件编号是捕获顺序，完整场景及 artifactRefs 见 [QA 报告](../qa.md)。现有 Go 全套测试通过与专门复现探针发现缺陷分别记录，不能把 cap 探针的 PASS 当作分页业务验收通过。

原 cap/race 临时源文件在第一次清理时被删除，原日志 46/47/49 保留。57/58 是明确标注的重建源，已在同一冻结 QA 副本重新执行，对应当前日志 59/60；不是原文件字节级恢复声明。HEAD 分页行为的首次对照见 47；基线打折查询的 total 算法及前置截断见 61。

为避免被 Go 工具自动纳入项目包，重建源在交付时改名为 `.go.txt`，文件内容不变。需要重放时，将它们复制到一个隔离项目副本的对应目录：

| 文本附件 | 隔离副本内目标 |
|---|---|
| `57-reconstructed-cap-probe.go.txt` | `internal/application/service/manual_qa_cap_test.go` |
| `58-reconstructed-race-probe.go.txt` | `internal/application/service/manual_qa_pointer_race_test.go` |

在该副本运行：

```sh
go test ./internal/application/service -run 'TestManualQA(SearchCap|SaleCap)' -v
go test -race ./internal/application/service -run TestManualQASharedPointerRace -count=1 -v
```

cap 探针输出 total、returned 与 total_pages，仅采集行为；应与预期完整页和总数比较。race 预期能够重现当前缺陷并以非零状态退出，不是可长期保留的正常回归测试。执行后移除隔离副本中的临时探针。测试无需真实数据库或 Steam 连接。

23-api-scenarios.sh 是隔离 HTTP 场景脚本；默认地址为 127.0.0.1:19081，包含写入和删除，仅应对隔离测试实例运行。主代理另在 19082 亲自复核，见 ../runtime-evidence/08-root-manual-http.txt，测试进程已停止。
