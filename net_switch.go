package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	// --- 1. 自动管理员权限检查 ---
	if !isAdmin() {
		fmt.Println("正在尝试获取管理员权限...")
		runMeElevated()
		return // 退出当前非管理员进程
	}

	// --- 2. 主程序逻辑 ---
	fmt.Println("---------------------------------------------")
	fmt.Println("   Windows 网络优先级切换工具 (懒人版)")
	fmt.Println("   已获取管理员权限，双击即可运行")
	fmt.Println("---------------------------------------------")

	// 获取网卡列表
	interfaces := getInterfaces()
	if len(interfaces) == 0 {
		fmt.Println("未检测到有效的网络接口，请检查系统设置。")
		pause()
		return
	}

	// 打印菜单
	fmt.Println("\n当前可用网络接口：")
	for i, name := range interfaces {
		fmt.Printf(" [%d] %s\n", i+1, name)
	}

	reader := bufio.NewReader(os.Stdin)

	// --- 3. 选择主网络 ---
	mainIndex := getUserChoice(reader, "\n请输入【主网络】前面的数字: ", len(interfaces))
	mainNetName := interfaces[mainIndex-1]

	// --- 4. 选择备用网络 ---
	fmt.Print("请输入【备用网络】前面的数字 (直接回车表示不设置): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	
	var backupNetName string
	if input != "" {
		idx, err := strconv.Atoi(input)
		if err == nil && idx > 0 && idx <= len(interfaces) {
			backupNetName = interfaces[idx-1]
		} else {
			fmt.Println("输入无效或跳过，将不配置备用网络。")
		}
	}

	// 避免主备网络选了同一个
	if mainNetName == backupNetName {
		fmt.Println("提示：主网络和备用网络不能相同，备用网络将被忽略。")
		backupNetName = ""
	}

	fmt.Println("\n正在配置中，请稍候...")

	// 执行设置
	if err := setInterfaceMetric(mainNetName, 1); err != nil {
		fmt.Printf("❌ 设置主网络 [%s] 失败: %v\n", mainNetName, err)
	} else {
		fmt.Printf("✅ 成功：主网络 [%s] 优先级已设为最高 (1)。\n", mainNetName)
	}

	if backupNetName != "" {
		if err := setInterfaceMetric(backupNetName, 100); err != nil {
			fmt.Printf("❌ 设置备用网络 [%s] 失败: %v\n", backupNetName, err)
		} else {
			fmt.Printf("✅ 成功：备用网络 [%s] 优先级已设为最低 (100)。\n", backupNetName)
		}
	}

	fmt.Println("\n配置完成！")
	pause()
}

// --- 辅助函数 ---

// 检查是否具有管理员权限
func isAdmin() bool {
	_, err := os.Open("\\\\.\\PHYSICALDRIVE0")
	return err == nil
}

// 重新以管理员身份运行自己
func runMeElevated() {
	exe, _ := os.Executable()
	cmd := exec.Command("powershell", "Start-Process", exe, "-Verb", "RunAs")
	cmd.Start()
	os.Exit(0)
}

// 获取网络接口名称列表
func getInterfaces() []string {
	// 使用 netsh 获取列表
	cmd := exec.Command("netsh", "interface", "show", "interface")
	// 注意：Windows命令行默认为GBK编码，Go处理可能会有乱码风险
	// 但如果只做字符串分割提取名称，通常可以直接使用
	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}

	var names []string
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过空行和标题行 (简单的特征判断：不包含"接口名称"或"Interface Name")
		if line == "" || strings.Contains(line, "----") || strings.Contains(line, "Interface Name") || strings.Contains(line, "接口名称") {
			continue
		}

		// netsh 输出格式通常是：AdminState State Type InterfaceName
		// 例如：已启用  已连接  专用  以太网
		// 我们按空格分割
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			// 名称是第4列及其之后的所有内容（防止名称中有空格，如 "Wi-Fi 2"）
			name := strings.Join(parts[3:], " ")
			names = append(names, name)
		}
	}
	return names
}

// 获取用户输入的数字
func getUserChoice(r *bufio.Reader, prompt string, max int) int {
	for {
		fmt.Print(prompt)
		input, _ := r.ReadString('\n')
		input = strings.TrimSpace(input)
		idx, err := strconv.Atoi(input)
		if err == nil && idx > 0 && idx <= max {
			return idx
		}
		fmt.Printf("输入错误，请输入 1 到 %d 之间的数字。\n", max)
	}
}

// 执行设置命令
func setInterfaceMetric(name string, metric int) error {
	// 隐藏窗口执行，避免闪烁
	cmd := exec.Command("netsh", "interface", "ip", "set", "interface", name, fmt.Sprintf("metric=%d", metric))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

// 暂停，等待用户按键，防止双击运行后窗口直接消失
func pause() {
	fmt.Println("\n请按回车键关闭窗口...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	time.Sleep(500 * time.Millisecond) 
}
