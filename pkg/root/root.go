package root

import (
	"fmt"
)

type Options struct {
	KubeConfig string   `json:"kubeConfig"`
	Args       []string `json:"arg"`
}

func (op *Options) Print() {
	content := `
 .----------------.  .----------------.  .----------------. 
| .--------------. || .--------------. || .--------------. |
| |   ______     | || |  ___  ____   | || |  _________   | |
| |  |_   _ \    | || | |_  ||_  _|  | || | |_   ___  |  | |
| |    | |_) |   | || |   | |_/ /    | || |   | |_  \_|  | |
| |    |  __'.   | || |   |  __'.    | || |   |  _|  _   | |
| |   _| |__) |  | || |  _| |  \ \_  | || |  _| |___/ |  | |
| |  |_______/   | || | |____||____| | || | |_________|  | |
| |              | || |              | || |              | |
| '--------------' || '--------------' || '--------------' |
 '----------------'  '----------------'  '----------------' 

The default working directory is /bke. 
Other working directories can be specified using the environment variable BKE_WORKSPACE.
`
	fmt.Print(content)
}
