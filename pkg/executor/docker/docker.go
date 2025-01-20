package docker

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	dockerapi "github.com/docker/docker/client"
	specs "github.com/opencontainers/image-spec/specs-go/v1"
)

// DockerClient is the interface for Docker client.
type DockerClient interface {
	GetClient() *dockerapi.Client
	ImageList() ([]ImageRef, error)
	HasImage(image string) bool
	Load(imageFile string) (string, error)
	Save(image, path string) error
	Tag(srcImage, targetImage string) error
	Pull(image ImageRef, options utils.RetryOptions) error
	Push(image ImageRef) error
	Remove(ref ImageRef) error
	EnsureImageExists(image ImageRef, options utils.RetryOptions) error

	Run(config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *specs.Platform, containerName string) error
	ContainerStop(containerId string) error
	ContainerRemove(containerId string) error
	ContainerExists(containerName string) (types.ContainerJSON, bool)
	EnsureContainerRun(containerId string) (bool, error)
	Exec(containerID string, command []string) (ExecResult, error)
	CopyFromContainer(containerId, srcPath, dstPath string) error
}

type Client struct {
	Client *dockerapi.Client
	ctx    context.Context
}

type ImageRef struct {
	Image    string `json:"image"`
	Username string `json:"username"`
	Password string `json:"password"`
	Platform string `json:"platform,omitempty"`
}

type ContainerRef struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

const dockerSock = "/var/run/docker.sock"

func NewDockerClient() (DockerClient, error) {
	if !utils.Exists(dockerSock) {
		return nil, errors.New("docker service does not exist. ")
	}

	ctx := context.Background()
	cli, err := dockerapi.NewClientWithOpts(dockerapi.FromEnv, dockerapi.WithAPIVersionNegotiation())
	if err != nil {
		log.Debugf("get container runtime client err:", err)
		return nil, err
	}
	return &Client{
		Client: cli,
		ctx:    ctx,
	}, nil
}

func (c *Client) Close() {
	_ = c.Client.Close()
}

func (c *Client) GetClient() *dockerapi.Client {
	return c.Client
}

func (c *Client) ImageList() ([]ImageRef, error) {
	// docker images
	var localImages []ImageRef

	images, err := c.Client.ImageList(c.ctx, types.ImageListOptions{})
	if err != nil {
		return nil, err
	}

	for _, image := range images {
		for _, name := range image.RepoTags {
			localImages = append(localImages, ImageRef{name, "", "", ""})
		}
	}
	return localImages, nil
}

func (c *Client) HasImage(image string) bool {
	all, err := c.ImageList()
	if err != nil {
		log.Errorf("list image act error: %v", err)
	}
	for _, item := range all {
		if item.Image == image {
			return true
		}
	}
	return false
}
func (c *Client) Tag(srcImage string, targetImage string) error {
	// docker tag xxxx xxxx
	if err := c.Client.ImageTag(c.ctx, srcImage, targetImage); err != nil {
		return err
	}
	return nil
}

func (c *Client) ContainerExists(containerName string) (types.ContainerJSON, bool) {
	containerInfo, _ := c.Client.ContainerInspect(c.ctx, containerName)
	// Check whether the mirror warehouse already exists
	if containerInfo.ContainerJSONBase != nil {
		return containerInfo, true
	}
	return types.ContainerJSON{}, false

}
func (c *Client) ContainerRemove(containerId string) error {
	// docker rm
	containerRemoveOptions := types.ContainerRemoveOptions{Force: true}
	if err := c.Client.ContainerRemove(c.ctx, containerId, containerRemoveOptions); err != nil {
		log.Debugf("remove container %s error: %v", containerId, err)
		return err
	}
	return nil
}

func (c *Client) ContainerStop(containerId string) error {
	// docker stop
	if err := c.Client.ContainerStop(c.ctx, containerId, container.StopOptions{}); err != nil {
		log.Debugf("stop container %s error: %v", containerId, err)
		return err
	}
	return nil
}

func (c *Client) Save(image, path string) error {
	resp, err := c.Client.ImageSave(c.ctx, []string{image})
	if err != nil {
		return nil
	}
	body, err := io.ReadAll(resp)
	if err != nil {
		return err
	}
	err = os.WriteFile(path, body, 0644)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) Load(image string) (string, error) {
	// docker load ./xxxx.tar
	file, err := os.OpenFile(image, os.O_RDONLY, 0644)
	if err != nil {
		return " ", err
	}
	resp, err := c.Client.ImageLoad(c.ctx, file, false)
	if err != nil {
		return " ", err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	tag := strings.Replace(strings.Split(string(body), ":")[3], "\\n\"}", "", -1)
	imageSource := strings.TrimSpace(strings.Split(string(body), ":")[2] + ":" + tag)
	return imageSource, nil
}

func (c *Client) imagePull(image string, imagePullOptions types.ImagePullOptions,
	retryOptions utils.RetryOptions) (io.ReadCloser, error) {
	var reader io.ReadCloser
	var err error

	for i := 0; i < retryOptions.MaxRetry; i++ {
		reader, err = c.Client.ImagePull(c.ctx, image, imagePullOptions)
		if err == nil {
			return reader, nil
		}
		log.BKEFormat(log.WARN, fmt.Sprintf("Image %s pull failed: %v, retrying (%d/%d)...", image, err, i+1,
			retryOptions.MaxRetry))
		time.Sleep(retryOptions.Delay * time.Second)
	}

	return nil, fmt.Errorf("failed to pull image %s after %d attempts: %w", image, retryOptions.MaxRetry, err)
}

func (c *Client) imageInspectWithRaw(image string, retryOptions utils.RetryOptions) (types.ImageInspect, error) {
	var inspect types.ImageInspect
	var err error

	for i := 0; i < retryOptions.MaxRetry; i++ {
		inspect, _, err = c.Client.ImageInspectWithRaw(c.ctx, image)
		if err == nil {
			return inspect, nil
		}
		log.BKEFormat(log.WARN, fmt.Sprintf("Image %s inspect failed: %v, retrying (%d/%d)...", image, err, i+1,
			retryOptions.MaxRetry))
		time.Sleep(retryOptions.Delay * time.Second)
	}

	return inspect, fmt.Errorf("failed to inspect image %s after %d attempts: %w", image, retryOptions.MaxRetry, err)
}

// Pull pulls the image from the registry.
func (c *Client) Pull(image ImageRef, retryOptions utils.RetryOptions) error {
	imagePullOptions := types.ImagePullOptions{}
	if len(image.Username) != 0 && len(image.Password) != 0 {
		authConfig := types.AuthConfig{
			Username: image.Username,
			Password: image.Password,
		}
		encodedJSON, err := json.Marshal(authConfig)
		if err != nil {
			return err
		}
		authStr := base64.URLEncoding.EncodeToString(encodedJSON)
		imagePullOptions.RegistryAuth = authStr
	}
	if len(image.Platform) > 0 {
		imagePullOptions.Platform = image.Platform
	}

	reader, err := c.imagePull(image.Image, imagePullOptions, retryOptions)
	if err != nil {
		return err
	}
	out, _ := os.Create(filepath.Join(os.TempDir(), "bke-download-image.log"))
	wt := bufio.NewWriter(out)
	defer func() {
		_ = out.Close()
	}()
	_, _ = io.Copy(wt, reader)
	_ = wt.Flush()
	if image.Platform != "" {
		inspect, err := c.imageInspectWithRaw(image.Image, retryOptions)
		if err != nil {
			return err
		}
		if !strings.Contains(inspect.Architecture, image.Platform) {
			return errors.New(fmt.Sprintf("Image %s Architecture %s is different from the expected architecture %s",
				image.Image, inspect.Architecture, image.Platform))
		}
	}
	return nil
}

// Push pushes the image to the registry.
func (c *Client) Push(image ImageRef) error {
	authConfig := types.AuthConfig{
		Username: image.Username,
		Password: image.Password,
	}
	encodedJSON, err := json.Marshal(authConfig)
	if err != nil {
		return err
	}
	authStr := base64.URLEncoding.EncodeToString(encodedJSON)
	imagePushOptions := types.ImagePushOptions{All: true, RegistryAuth: authStr}
	if len(image.Platform) > 0 {
		imagePushOptions.Platform = image.Platform
	}

	closer, err := c.Client.ImagePush(c.ctx, image.Image, imagePushOptions)
	if err != nil {
		return err
	}
	out, _ := os.Create(filepath.Join(os.TempDir(), "bke-push-image.log"))
	wt := bufio.NewWriter(out)
	defer func() {
		_ = out.Close()
	}()
	_, _ = io.Copy(wt, closer)
	_ = wt.Flush()
	return nil
}

// Remove removes the image from the local registry.
func (c *Client) Remove(ref ImageRef) error {
	_, err := c.Client.ImageRemove(c.ctx, ref.Image, types.ImageRemoveOptions{Force: true})
	if err != nil {
		return err
	}
	return nil
}

// Run runs the container.
func (c *Client) Run(config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *specs.Platform, containerName string) error {
	resp, err := c.Client.ContainerCreate(c.ctx, config, hostConfig, networkingConfig, platform, containerName)
	if err != nil {
		return err
	}
	if err := c.Client.ContainerStart(c.ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		if err != nil {
			return err
		}
	}
	log.Debugf("container ID %s", resp.ID)
	return nil
}

// EnsureImageExists ensures the image exists in the local registry.
func (c *Client) EnsureImageExists(image ImageRef, retryOptions utils.RetryOptions) error {
	imageInspect, err := c.imageInspectWithRaw(image.Image, retryOptions)
	if err != nil {
		log.BKEFormat(log.WARN, fmt.Sprintf("Get image %s inspect failed: %v", image.Image, err))
	}
	if imageInspect.ID == "" {
		log.BKEFormat(log.INFO, fmt.Sprintf("Image %s is downloading", image.Image))
		err := c.Pull(image, retryOptions)
		if err != nil {
			return err
		}
	}
	return nil
}

// EnsureContainerRun ensures the container exists and running.
func (c *Client) EnsureContainerRun(containerId string) (bool, error) {
	containerInfo, _ := c.Client.ContainerInspect(c.ctx, containerId)
	// Check whether the mirror warehouse already exists
	if containerInfo.ContainerJSONBase != nil {
		if containerInfo.State.Running {
			return true, nil
		}
		err := c.Client.ContainerStart(c.ctx, containerInfo.ID, types.ContainerStartOptions{})
		if err == nil {
			log.BKEFormat(log.INFO, "The image registry service already running")
			return true, nil
		}
		err = c.Client.ContainerRemove(c.ctx, containerInfo.ID, types.ContainerRemoveOptions{Force: true})
		if err != nil {
			log.BKEFormat(log.ERROR, "Failed to delete the image registry service")
			return false, err
		}
	}
	return false, nil
}
