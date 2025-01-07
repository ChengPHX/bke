package timezone

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	configinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
	"gitee.com/openfuyao/bkecommon/ntp"

	"gitee.com/openfuyao/bkeadm/pkg/server"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/xdaemon"
)

var (
	//go:embed Shanghai
	localtime     []byte
	localtimePath = "/etc/localtime"
	timezone      = "Asia/Shanghai"
	timezonePath  = "/etc/timezone"
)

func SetTimeZone() error {
	if utils.Exists(timezonePath) {
		tz, err := os.ReadFile(timezonePath)
		if err != nil {
			return err
		}
		if string(tz) == timezone {
			return nil
		}
	}
	_ = os.Remove(localtimePath)
	err := os.WriteFile(localtimePath, localtime, 0644)
	if err != nil {
		return err
	}

	err = os.WriteFile(timezonePath, []byte(timezone), 0644)
	if err != nil {
		return err
	}
	return nil
}

func NTPServer(ntpServer, hostIP string, online bool) (string, error) {

	if ntpServer != utils.LocalNTPName {
		err := ntp.Date(ntpServer)
		if err == nil {
			return ntpServer, nil
		}
		if online {
			for i := 0; i < 2; i++ {
				time.Sleep(2 * time.Second)
				err = ntp.Date(ntpServer)
				if err == nil {
					return ntpServer, nil
				}
			}
			return "", errors.New(fmt.Sprintf("Failed to connect to the ntp server %s", ntpServer))
		}
	}

	if ntpServer != utils.LocalNTPName && ntpServer != configinit.DefaultNTPServer {
		return "", errors.New(fmt.Sprintf("ntp server %s is unreachable", ntpServer))
	}

	bin, err := utils.ExecPath()
	if err != nil {
		return "", errors.New(fmt.Sprintf("Failed to obtain the execution path %s", err.Error()))
	}

	env := os.Environ()
	env = append(env, "bke="+bin)
	cmd := &exec.Cmd{
		Path:        bin,
		Args:        []string{bin, "start", "ntpserver", "--systemd"},
		Env:         env,
		SysProcAttr: xdaemon.NewSysProcAttr(),
	}
	err = cmd.Start()
	if err != nil {
		return "", err
	}
	if !server.TryConnectNTPServer(fmt.Sprintf("127.0.0.1:%d", utils.DefaultNTPServerPort)) {
		return "", errors.New(fmt.Sprintf("Failed to connect to the ntp server %s", fmt.Sprintf("127.0.0.1:%d", utils.DefaultNTPServerPort)))
	}
	return fmt.Sprintf("%s:%d", hostIP, utils.DefaultNTPServerPort), nil
}
