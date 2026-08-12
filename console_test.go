package console

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func captureOutput(f func()) (stdout, stderr string) {
	var bufOut, bufErr bytes.Buffer
	c := New(
		WithOutput(&bufOut),
		WithErrorOutput(&bufErr),
		WithColors(false),
	)
	oldStd := std
	std = c
	defer func() { std = oldStd }()
	f()
	return bufOut.String(), bufErr.String()
}

func TestBasicLog(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Log("测试 Log 方法")
		Info("测试 Info 方法")
		Warn("测试 Warn 方法")
		Error("测试 Error 方法")
		Debug("测试 Debug 方法")
	})

	if !strings.Contains(stdout, "测试 Log 方法") {
		t.Error("Log 输出未包含预期内容")
	}
	if !strings.Contains(stdout, "ℹ️") || !strings.Contains(stdout, "测试 Info 方法") {
		t.Error("Info 输出未包含预期内容或图标")
	}
	if !strings.Contains(stdout, "⚠️") || !strings.Contains(stdout, "测试 Warn 方法") {
		t.Error("Warn 输出未包含预期内容或图标")
	}
	if !strings.Contains(stdout, "🔍") || !strings.Contains(stdout, "测试 Debug 方法") {
		t.Error("Debug 输出未包含预期内容或图标")
	}
}

func TestBasicLogFormatted(t *testing.T) {
	stdout, stderr := captureOutput(func() {
		Logf("用户 %s 的年龄是 %d", "张三", 25)
		Infof("已处理 %d 个文件", 100)
		Warnf("警告: %s", "磁盘空间不足")
		Errorf("错误: %v", "文件不存在")
		Debugf("调试信息: %x", 255)
	})

	if !strings.Contains(stdout, "用户 张三 的年龄是 25") {
		t.Error("Logf 格式化输出错误")
	}
	if !strings.Contains(stdout, "已处理 100 个文件") {
		t.Error("Infof 格式化输出错误")
	}
	if !strings.Contains(stdout, "警告: 磁盘空间不足") {
		t.Error("Warnf 格式化输出错误")
	}
	if !strings.Contains(stderr, "错误: 文件不存在") {
		t.Error("Errorf 错误输出或格式化错误")
	}
	if !strings.Contains(stdout, "调试信息: ff") {
		t.Error("Debugf 格式化输出错误")
	}
}

func TestErrorGoesToStderr(t *testing.T) {
	stdout, stderr := captureOutput(func() {
		Error("错误消息")
		Log("普通消息")
	})

	if strings.Contains(stdout, "错误消息") {
		t.Error("Error 输出应写入 stderr 而非 stdout")
	}
	if !strings.Contains(stderr, "错误消息") {
		t.Error("Error 输出未写入 stderr")
	}
	if !strings.Contains(stdout, "普通消息") {
		t.Error("普通消息未写入 stdout")
	}
}

func TestCount(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Count("点击次数")
		Count("点击次数")
		Count("点击次数")
		CountReset("点击次数")
	})

	if !strings.Contains(stdout, "点击次数: 1") {
		t.Error("Count 第一次计数应为 1")
	}
	if !strings.Contains(stdout, "点击次数: 2") {
		t.Error("Count 第二次计数应为 2")
	}
	if !strings.Contains(stdout, "点击次数: 3") {
		t.Error("Count 第三次计数应为 3")
	}
	if !strings.Contains(stdout, "点击次数: 计数器已重置") {
		t.Error("CountReset 输出错误")
	}
}

func TestCountDefaultLabel(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Count("")
		Count("")
	})

	if !strings.Contains(stdout, "default: 1") {
		t.Error("空标签 Count 应使用 default 标签")
	}
	if !strings.Contains(stdout, "default: 2") {
		t.Error("空标签 Count 计数错误")
	}
}

func TestCountResetNonExistent(t *testing.T) {
	_, stderr := captureOutput(func() {
		CountReset("不存在的计数器")
	})

	if !strings.Contains(stderr, "不存在的计数器: 计数器不存在") {
		t.Error("重置不存在的计数器应输出错误到 stderr")
	}
}

func TestCountResetDefaultLabel(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Count("")
		CountReset("")
	})

	if !strings.Contains(stdout, "default: 计数器已重置") {
		t.Error("空标签 CountReset 应重置 default 计数器")
	}
}

func TestTimer(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Time("操作1")
		time.Sleep(10 * time.Millisecond)
		TimeLog("操作1")
		time.Sleep(10 * time.Millisecond)
		TimeEnd("操作1")
	})

	if !strings.Contains(stdout, "操作1: 计时器已启动") {
		t.Error("Time 启动消息缺失")
	}
	if !strings.Contains(stdout, "操作1: ") {
		t.Error("TimeLog 耗时输出缺失")
	}
	if strings.Contains(stdout, "计时器不存在") {
		t.Error("存在的计时器不应输出不存在错误")
	}
}

func TestTimerDuplicateStart(t *testing.T) {
	_, stderr := captureOutput(func() {
		Time("重复计时器")
		Time("重复计时器")
	})

	if !strings.Contains(stderr, "重复计时器: 计时器已存在") {
		t.Error("重复启动计时器应输出错误")
	}
}

func TestTimerNonExistent(t *testing.T) {
	_, stderr := captureOutput(func() {
		TimeEnd("不存在的计时器")
		TimeLog("不存在的计时器")
	})

	if !strings.Contains(stderr, "不存在的计时器: 计时器不存在") {
		t.Error("操作不存在的计时器应输出错误")
	}
}

func TestTimerDefaultLabel(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Time("")
		TimeEnd("")
	})

	if !strings.Contains(stdout, "default: 计时器已启动") {
		t.Error("空标签 Time 应使用 default")
	}
}

func TestTimeStamp(t *testing.T) {
	stdout, _ := captureOutput(func() {
		TimeStamp("事件1")
		TimeStamp("")
	})

	if !strings.Contains(stdout, "事件1: ") {
		t.Error("TimeStamp 输出缺失标签")
	}
	if !strings.Contains(stdout, "default: ") {
		t.Error("空标签 TimeStamp 应使用 default")
	}
}

func TestGroup(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Group("用户数据")
		Info("用户ID: 123")
		GroupEnd()
		GroupCollapsed("系统配置")
		Info("配置项: 123")
		GroupEnd()
	})

	if !strings.Contains(stdout, "▼ 用户数据") {
		t.Error("Group 输出缺失")
	}
	if !strings.Contains(stdout, "▶ 系统配置 (折叠)") {
		t.Error("GroupCollapsed 输出缺失")
	}
}

func TestGroupEndWithoutGroup(t *testing.T) {
	stdout, _ := captureOutput(func() {
		GroupEnd()
		GroupEnd()
		Group("测试")
		GroupEnd()
		GroupEnd()
		Log("正常输出")
	})

	if !strings.Contains(stdout, "正常输出") {
		t.Error("多余的 GroupEnd 不应影响后续输出")
	}
}

func TestDir(t *testing.T) {
	type User struct {
		ID   int
		Name string
		Age  int
	}

	user := User{ID: 1, Name: "李四", Age: 30}
	stdout, _ := captureOutput(func() {
		Dir(user)
		Dir(&user)
		Dir(map[string]interface{}{"key": "value"})
		Dir("简单字符串")
	})

	if !strings.Contains(stdout, "对象详细信息:") {
		t.Error("Dir 标题缺失")
	}
	if !strings.Contains(stdout, "ID: 1") || !strings.Contains(stdout, "Name: 李四") || !strings.Contains(stdout, "Age: 30") {
		t.Error("Dir 结构体字段输出缺失")
	}
	if !strings.Contains(stdout, "key: value") {
		t.Error("Dir Map 类型输出错误")
	}
	if !strings.Contains(stdout, "\"简单字符串\"") {
		t.Error("Dir 简单类型输出错误")
	}
}

func TestDirXML(t *testing.T) {
	type User struct {
		ID   int
		Name string
	}
	user := User{ID: 1, Name: "李四"}

	stdout, _ := captureOutput(func() {
		DirXML(user)
	})

	if !strings.Contains(stdout, "对象 XML/HTML 表示:") {
		t.Error("DirXML 标题缺失")
	}
	if !strings.Contains(stdout, "\"ID\": 1") || !strings.Contains(stdout, "\"Name\": \"李四\"") {
		t.Error("DirXML JSON 格式输出错误")
	}
}

func TestTable(t *testing.T) {
	type User struct {
		ID   int
		Name string
		Age  int
	}

	users := []User{
		{ID: 1, Name: "张三", Age: 25},
		{ID: 2, Name: "李四", Age: 30},
	}

	stdout, _ := captureOutput(func() {
		Table(users)
		Table([]int{1, 2, 3})
		Table(map[string]interface{}{"name": "王五", "age": 28})
		Table([]User{})
		Table("单个字符串")
	})

	if !strings.Contains(stdout, "ID") || !strings.Contains(stdout, "Name") || !strings.Contains(stdout, "Age") {
		t.Error("Table 结构体表头缺失")
	}
	if !strings.Contains(stdout, "张三") || !strings.Contains(stdout, "李四") {
		t.Error("Table 结构体数据缺失")
	}
	if !strings.Contains(stdout, "索引") {
		t.Error("Table 简单数组表头缺失")
	}
	if !strings.Contains(stdout, "键") || !strings.Contains(stdout, "值") {
		t.Error("Table Map 表头缺失")
	}
	if !strings.Contains(stdout, "空数组") {
		t.Error("Table 空数组应输出提示")
	}
}

func TestProfile(t *testing.T) {
	stdout, stderr := captureOutput(func() {
		Profile("分析1")
		time.Sleep(10 * time.Millisecond)
		ProfileEnd("分析1")
		ProfileEnd("不存在的分析器")
		Profile("分析2")
		Profile("分析2")
	})

	if !strings.Contains(stdout, "分析1: 性能分析器已启动") {
		t.Error("Profile 启动消息缺失")
	}
	if !strings.Contains(stdout, "分析1: 性能分析完成") {
		t.Error("ProfileEnd 完成消息缺失")
	}
	if !strings.Contains(stdout, "分析时长:") {
		t.Error("ProfileEnd 时长输出缺失")
	}
	if !strings.Contains(stderr, "不存在的分析器: 性能分析器未启动") {
		t.Error("ProfileEnd 未启动的应输出错误")
	}
	if !strings.Contains(stderr, "分析2: 性能分析器已在运行") {
		t.Error("重复启动 Profile 应输出错误")
	}
}

func TestAssert(t *testing.T) {
	_, stderr := captureOutput(func() {
		Assert(true, "应该通过的断言")
		Assert(false, "会失败的断言")
		Assert(false)
	})

	if strings.Contains(stderr, "应该通过的断言") {
		t.Error("true 的 Assert 不应输出任何内容")
	}
	if !strings.Contains(stderr, "会失败的断言") {
		t.Error("false 的 Assert 应输出消息")
	}
	if !strings.Contains(stderr, "Assertion failed") {
		t.Error("无消息的 false Assert 应输出默认错误")
	}
	if !strings.Contains(stderr, "at") {
		t.Error("Assert 失败应输出堆栈信息")
	}
}

func TestAssertf(t *testing.T) {
	_, stderr := captureOutput(func() {
		Assertf(1+1 == 2, "%d + %d == %d", 1, 1, 2)
		Assertf(1+1 == 3, "%d + %d != %d", 1, 1, 3)
	})

	if strings.Contains(stderr, "1 + 1 == 2") {
		t.Error("true 的 Assertf 不应输出")
	}
	if !strings.Contains(stderr, "1 + 1 != 3") {
		t.Error("false 的 Assertf 格式化输出错误")
	}
}

func TestTrace(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Trace("堆栈跟踪:")
		Trace()
	})

	if !strings.Contains(stdout, "堆栈跟踪:") {
		t.Error("Trace 参数未输出")
	}
	if !strings.Contains(stdout, "堆栈跟踪:") || !strings.Contains(stdout, "at ") {
		t.Error("Trace 堆栈输出缺失")
	}
}

func TestContext(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Context("用户上下文", map[string]string{"name": "张三"})
	})

	if !strings.Contains(stdout, "上下文 [用户上下文]:") {
		t.Error("Context 标题输出错误")
	}
	if !strings.Contains(stdout, "map[name:张三]") {
		t.Error("Context 数据输出错误")
	}
}

func TestCreateTask(t *testing.T) {
	stdout, stderr := captureOutput(func() {
		task := CreateTask("数据导入")
		task.Run(func() {
			time.Sleep(5 * time.Millisecond)
		})
		task.Success("导入成功")
		task.Fail("导入失败原因")
	})

	if !strings.Contains(stdout, "任务 '数据导入' 开始执行") {
		t.Error("Task.Run 开始消息缺失")
	}
	if !strings.Contains(stdout, "任务 '数据导入' 执行完成") {
		t.Error("Task.Run 完成消息缺失")
	}
	if !strings.Contains(stdout, "耗时:") {
		t.Error("Task.Run 耗时输出缺失")
	}
	if !strings.Contains(stdout, "任务 '数据导入' 成功: 导入成功") {
		t.Error("Task.Success 消息缺失")
	}
	if !strings.Contains(stderr, "任务 '数据导入' 失败: 导入失败原因") {
		t.Error("Task.Fail 消息缺失或输出位置错误")
	}
}

func TestMemory(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Memory()
	})

	if !strings.Contains(stdout, "内存使用情况:") {
		t.Error("Memory 标题缺失")
	}
	if !strings.Contains(stdout, "已分配内存:") {
		t.Error("Memory 已分配内存缺失")
	}
	if !strings.Contains(stdout, "总分配内存:") {
		t.Error("Memory 总分配内存缺失")
	}
	if !strings.Contains(stdout, "系统内存:") {
		t.Error("Memory 系统内存缺失")
	}
	if !strings.Contains(stdout, "GC 次数:") {
		t.Error("Memory GC 次数缺失")
	}
}

func TestMemoryJSON(t *testing.T) {
	jsonStr := MemoryJSON()
	if jsonStr == "" {
		t.Fatal("MemoryJSON 返回空字符串")
	}
	if jsonStr == "{}" {
		t.Fatal("MemoryJSON 返回空 JSON")
	}

	var mem MemoryStats
	err := json.Unmarshal([]byte(jsonStr), &mem)
	if err != nil {
		t.Fatalf("MemoryJSON 无法解析为 MemoryStats: %v", err)
	}
}

func TestDisableEnable(t *testing.T) {
	c := New(WithColors(false))
	var buf bytes.Buffer
	c.output = &buf

	c.Log("启用时输出")
	c.Disable()
	if !c.IsDisabled() {
		t.Error("Disable 后 IsDisabled 应为 true")
	}
	c.Log("禁用时不应输出")
	c.Enable()
	if c.IsDisabled() {
		t.Error("Enable 后 IsDisabled 应为 false")
	}
	c.Log("重新启用后输出")

	output := buf.String()
	if !strings.Contains(output, "启用时输出") {
		t.Error("启用时的输出缺失")
	}
	if strings.Contains(output, "禁用时不应输出") {
		t.Error("禁用时不应有输出")
	}
	if !strings.Contains(output, "重新启用后输出") {
		t.Error("重新启用后的输出缺失")
	}
}

func TestGlobalDisableEnable(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Enable()
		Log("启用1")
		Disable()
		Log("禁用")
		Enable()
		Log("启用2")
	})

	if IsDisabled() {
		t.Error("测试结束后应处于启用状态")
	}
	if !strings.Contains(stdout, "启用1") {
		t.Error("启用时的输出1缺失")
	}
	if strings.Contains(stdout, "禁用") {
		t.Error("禁用时不应有输出")
	}
	if !strings.Contains(stdout, "启用2") {
		t.Error("启用时的输出2缺失")
	}
}

func TestSetOutput(t *testing.T) {
	file, err := os.CreateTemp("", "console_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	c := New(WithColors(false))
	c.SetOutput(file)
	c.Log("写入文件的日志")

	file.Seek(0, 0)
	data := make([]byte, 1024)
	n, _ := file.Read(data)
	content := string(data[:n])

	if !strings.Contains(content, "写入文件的日志") {
		t.Error("SetOutput 后日志未写入指定文件")
	}
}

func TestCustomConsole(t *testing.T) {
	var bufOut, bufErr bytes.Buffer
	c := New(
		WithOutput(&bufOut),
		WithErrorOutput(&bufErr),
		WithColors(false),
	)

	c.Log("自定义 Log")
	c.Error("自定义 Error")
	c.Count("custom")
	c.Time("custom_timer")
	c.TimeEnd("custom_timer")

	out := bufOut.String()
	errOut := bufErr.String()

	if !strings.Contains(out, "自定义 Log") {
		t.Error("自定义 Console Log 输出错误")
	}
	if !strings.Contains(errOut, "自定义 Error") {
		t.Error("自定义 Console Error 输出错误")
	}
	if !strings.Contains(out, "custom: 1") {
		t.Error("自定义 Console Count 输出错误")
	}
}

func TestGetStandard(t *testing.T) {
	c := GetStandard()
	if c == nil {
		t.Fatal("GetStandard 返回 nil")
	}
	if c != std {
		t.Error("GetStandard 应返回标准实例 std")
	}
}

func TestClear(t *testing.T) {
	stdout, _ := captureOutput(func() {
		Clear()
	})
	_ = stdout
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input    uint64
		contains string
	}{
		{0, "0 B"},
		{512, "B"},
		{1024, "KB"},
		{1024 * 1024, "MB"},
		{1024 * 1024 * 1024, "GB"},
	}

	for _, tt := range tests {
		result := formatBytes(tt.input)
		if !strings.Contains(result, tt.contains) {
			t.Errorf("formatBytes(%d) = %q, 应包含 %q", tt.input, result, tt.contains)
		}
	}
}

func TestNewOptions(t *testing.T) {
	var buf bytes.Buffer
	c := New(
		WithOutput(&buf),
		WithErrorOutput(&buf),
		WithColors(false),
	)

	if c.output != &buf {
		t.Error("WithOutput 未生效")
	}
	if c.errorOutput != &buf {
		t.Error("WithErrorOutput 未生效")
	}
	if c.enableColors {
		t.Error("WithColors(false) 未生效")
	}
}

func TestConsoleIndependentState(t *testing.T) {
	var buf1, buf2 bytes.Buffer
	c1 := New(WithOutput(&buf1), WithColors(false))
	c2 := New(WithOutput(&buf2), WithColors(false))

	c1.Count("shared")
	c1.Count("shared")
	c2.Count("shared")

	if !strings.Contains(buf1.String(), "shared: 2") {
		t.Error("c1 的 Count 应为 2")
	}
	if !strings.Contains(buf2.String(), "shared: 1") {
		t.Error("c2 的 Count 应为独立的 1，不受 c1 影响")
	}
}
