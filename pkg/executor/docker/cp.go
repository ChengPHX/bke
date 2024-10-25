package docker

import (
	"github.com/docker/docker/pkg/archive"
)

func (c *Client) CopyFromContainer(containerId, srcPath, dstPath string) error {
	content, stat, err := c.Client.CopyFromContainer(c.ctx, containerId, srcPath)
	if err != nil {
		return err
	}
	defer content.Close()

	srcInfo := archive.CopyInfo{
		Path:       srcPath,
		Exists:     true,
		IsDir:      stat.Mode.IsDir(),
		RebaseName: "",
	}

	preArchive := content
	return archive.CopyTo(preArchive, srcInfo, dstPath)
}
