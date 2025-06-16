/*
 * MIT License
 *
 * Copyright (c) 2020 zh-five
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 *
 * NEW Copyright and LICENSE
 *
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 *
 * functions modified:
 * func Background modified log info
 * func Run modified log info
 * func startProc modified log info
 */

package xdaemon

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"

	"gopkg.openfuyao.cn/bkeadm/utils"
	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

const ENV_NAME = "XW_DAEMON_IDX"

// 运行时调用background的次数
var runIdx int = 0

// Daemon 守护进程
type Daemon struct {
	LogFile     string // 日志文件路径, 若不为空, 则子进程的标准输出和错误输出将记入此文件
	MaxCount    int    // 循环重启最大次数, 0表示不限制, 只要子进程异常退出就重启
	MaxError    int    // 子进程异常退出最大次数, 超过此次数则退出守护进程
	MinExitTime int64  // 子进程最小运行时间, 小于此时间则认为是异常退出, 单位秒
}

/*
Background 把本身程序转化为后台运行(启动一个子进程, 然后自己退出)
logFile 若不为空,子程序的标准输出和错误输出将记入此文件
isExit  启动子加进程后是否直接退出主程序, 若为false, 主程序返回*os.Process, 子程序返回 nil. 需自行判断处理
*/
func Background(logFile string, isExit bool) (*exec.Cmd, error) {
	// 判断为父进程还是子进程
	runIdx++
	envIdx, err := strconv.Atoi(os.Getenv(ENV_NAME))
	if err != nil {
		envIdx = 0
	}
	// 如果是子进程, 则直接返回 nil，退出
	if runIdx <= envIdx {
		return nil, nil
	}

	// 设置子进程环境变量
	env := os.Environ()
	env = append(env, fmt.Sprintf("%s=%d", ENV_NAME, runIdx))

	// 启动子进程
	cmd, err := startProc(os.Args, env, logFile)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to start the child process pid %d %s", os.Getpid(), err.Error()))
		return nil, err
	}
	log.BKEFormat(log.INFO, "Succeeded in starting the child process")

	if isExit {
		os.Exit(0)
	}
	return cmd, nil
}

// NewDaemon 创建一个新的守护进程实例
func NewDaemon(logFile string) *Daemon {
	return &Daemon{
		LogFile:     logFile, // 日志文件路径
		MaxCount:    0,
		MaxError:    3,
		MinExitTime: 10,
	}
}

func (d *Daemon) Run() {
	//启动一个守护进程后退出
	_, _ = Background(d.LogFile, true)

	// 守护进程启动一个子进程, 循环监视
	var t int64
	errNum := 0
	count := 1
	for {
		// daemon 信息描述
		dInfo := fmt.Sprintf("daemon(pid:%d; count:%d/%d; errNum:%d/%d):",
			os.Getpid(), count, d.MaxCount, errNum, d.MaxError)
		if errNum > d.MaxError {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Too many times a child process failed to be started and quit %s", dInfo))
			os.Exit(1)
		}
		if d.MaxCount > 0 && count > d.MaxCount {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Too many restarts %s", dInfo))
			os.Exit(0)
		}
		count++

		t = time.Now().Unix() // 启动时间戳
		cmd, err := Background(d.LogFile, false)
		if err != nil { // 启动失败
			log.BKEFormat(log.ERROR, fmt.Sprintf("The child process failed to start. %s", err.Error()))
			errNum++
			continue
		}

		// 子进程
		if cmd == nil {
			log.BKEFormat(log.INFO, fmt.Sprintf("child process pid=%d: began to run ...", os.Getpid()))
			break
		}

		// 父进程: 等待子进程退出
		err = cmd.Wait()
		// 子进程运行秒数
		dat := time.Now().Unix() - t
		// 异常退出
		if dat < d.MinExitTime {
			errNum++
		} else { // 正常退出
			errNum = 0
		}
		log.BKEFormat(log.INFO, fmt.Sprintf("%s Listen to child process (%d) exit, run for %d seconds: %v\n", dInfo, cmd.ProcessState.Pid(), dat, err))
	}
}

func startProc(args, env []string, logFile string) (*exec.Cmd, error) {
	bin, err := utils.ExecPath()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("Failed to obtain the execution path %s", err.Error()))
	}
	cmd := &exec.Cmd{
		Path:        bin,
		Env:         env,
		Args:        args,
		SysProcAttr: NewSysProcAttr(),
	}
	// 设置标准输入输出
	if logFile != "" {
		stdout, err := os.OpenFile(logFile, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0666)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("error opening log file: %s %s", logFile, err.Error()))
			return nil, err
		}
		cmd.Stderr = stdout
		cmd.Stdout = stdout
	}

	err = cmd.Start()
	if err != nil {
		return nil, err
	}

	return cmd, nil
}
