# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

工单闭环超期的严重告警老是提前报，帮我修一下。

现象：

1. 规程是异常工单 4 小时内派单、24 小时内闭环。现在一张已经派单但还没闭环的工单，创建后刚过 20 小时就被后台判成闭环超期，直接产生一条 critical 告警「work order ... missed its closure deadline」。
2. GET /api/workorders 里这张工单的 close_deadline 比 created_at 只晚 20 小时，跟配置里的 work_order_close_window = 24h 对不上；dispatch_deadline 是 created_at + 4 小时，这个是对的。
3. 把 work_order_close_window 调成 48h 也一样提前报，不是卡在某个固定上限上。
4. 派单超期的 warning 告警是准的：4 小时之内不报，超过 4 小时才报。
5. 在窗口内已经闭环的工单不会产生闭环超期告警，这部分也是对的。
6. 值班长每天被这些提前报的 critical 告警骚扰，月度统计里的「超期工单」数量也被多算了。

复现：上报一次异常建单并立刻派单，把时间推进到创建后 20~23 小时之间跑一次后台巡检，看有没有 critical 的闭环超期告警；再推进到 25 小时，这时候应该有。

期望行为：
- 闭环期限就是创建时间加上配置的闭环窗口（默认 24 小时），跟派单窗口无关；
- 创建后 23 小时还没闭环不产生告警，超过 24 小时才产生 critical 闭环超期告警（source=work_order）；
- 派单窗口的行为不变：3 小时不报、5 小时报 warning；
- 已经闭环的工单永远不产生闭环超期告警。

修完请保证 go test -timeout=180s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t019-03
- 仓库地址：https://github.com/11DingKing/go-eb409f-t019-03.git
- parent SHA：2eef7bc3e8bc359e23ab52020ce0384333fb877f

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t019-03.git bug-repro
cd bug-repro
git checkout --detach 2eef7bc3e8bc359e23ab52020ce0384333fb877f
go test -timeout=120s -count=1 -v -run "TestClosureOverdueAlarmHonoursTwentyFourHourWindow|TestDispatchOverdueAlarmHonoursFourHourWindow|TestClosedWorkOrderRaisesNoClosureAlarm" ./internal/service/
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v -run "TestClosureOverdueAlarmHonoursTwentyFourHourWindow|TestDispatchOverdueAlarmHonoursFourHourWindow|TestClosedWorkOrderRaisesNoClosureAlarm" ./internal/service/
=== RUN   TestClosureOverdueAlarmHonoursTwentyFourHourWindow
    deadline_alarm_test.go:37: closure alarm raised 23h after creation (critical: work order WO-1 missed its closure deadline); the closure window is 24h
--- FAIL: TestClosureOverdueAlarmHonoursTwentyFourHourWindow (0.01s)
=== RUN   TestDispatchOverdueAlarmHonoursFourHourWindow
--- PASS: TestDispatchOverdueAlarmHonoursFourHourWindow (0.00s)
=== RUN   TestClosedWorkOrderRaisesNoClosureAlarm
--- PASS: TestClosedWorkOrderRaisesNoClosureAlarm (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/service	0.036s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v -run "TestClosureOverdueAlarmHonoursTwentyFourHourWindow|TestDispatchOverdueAlarmHonoursFourHourWindow|TestClosedWorkOrderRaisesNoClosureAlarm" ./internal/service/
=== RUN   TestClosureOverdueAlarmHonoursTwentyFourHourWindow
    deadline_alarm_test.go:37: closure alarm raised 23h after creation (critical: work order WO-1 missed its closure deadline); the closure window is 24h
--- FAIL: TestClosureOverdueAlarmHonoursTwentyFourHourWindow (0.00s)
=== RUN   TestDispatchOverdueAlarmHonoursFourHourWindow
--- PASS: TestDispatchOverdueAlarmHonoursFourHourWindow (0.00s)
=== RUN   TestClosedWorkOrderRaisesNoClosureAlarm
--- PASS: TestClosedWorkOrderRaisesNoClosureAlarm (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/service	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s -count=1 -v -run 'TestClosureOverdueAlarmHonoursTwentyFourHourWindow|TestDispatchOverdueAlarmHonoursFourHourWindow|TestClosedWorkOrderRaisesNoClosureAlarm' ./internal/service/
2. 全量回归通过：go test -timeout=180s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. gofmt -l . 无输出，go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：闭环超期 critical 告警在创建后 23 小时不出现、25 小时出现且 source=work_order / severity=critical；派单超期 warning 告警 3 小时不出现、5 小时出现；已闭环工单不产生闭环超期告警。覆盖窗口内、窗口外与已闭环三类边界
6. 不得通过修改或跳过测试、放宽断言使结果变绿
