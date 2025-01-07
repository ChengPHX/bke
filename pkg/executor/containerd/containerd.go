package containerd

import (
	"context"
	"errors"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"github.com/containerd/containerd"
	"github.com/containerd/containerd/containers"
	"github.com/containerd/containerd/namespaces"
	pb "k8s.io/cri-api/pkg/apis/runtime/v1"
)

type ContainerdClient interface {
	GetClient() *containerd.Client
	Pull(Image ImageRef) error
	ContainerExists(containerName string) (containers.Container, bool)
	//Push(Image ImageRef) (readClose io.ReadCloser, err error)
	Close()
	Run(cs ContainerSpec) error
}

type ImageRef struct {
	Image    string `json:"image"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type Client struct {
	imageClient pb.ImageServiceClient
	condClient  *containerd.Client
	ctx         context.Context
	cancel      context.CancelFunc
}

var (
	containerdSock      = "unix:///var/run/containerd/containerd.sock"
	containerdNamespace = "k8s.io"
	containerdSockLinux = "/var/run/containerd/containerd.sock"
)

func NewContainedClient() (ContainerdClient, error) {
	if !utils.Exists(containerdSockLinux) {
		return nil, errors.New("containerd service does not exist. ")
	}
	imageClient, _, err := getImageClient(containerdSock)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	ctx = namespaces.WithNamespace(ctx, containerdNamespace)
	condClient, err := containerd.New(containerdSockLinux)
	if err != nil {
		return nil, err
	}
	var cancel context.CancelFunc
	ctx, cancel = context.WithCancel(ctx)
	return &Client{
		imageClient: imageClient,
		condClient:  condClient,
		ctx:         ctx,
		cancel:      cancel,
	}, nil
}

func (c *Client) Close() {
	if c.condClient != nil {
		_ = c.condClient.Close()
	}
}

func (c *Client) GetClient() *containerd.Client {
	return c.condClient
}

func (c *Client) Pull(image ImageRef) error {
	request := &pb.PullImageRequest{
		Image: &pb.ImageSpec{
			Image: image.Image,
		},
	}
	if image.Username != "" && image.Password != "" {
		request.Auth = &pb.AuthConfig{
			Username: image.Username,
			Password: image.Password,
		}
	}

	log.Debugf("PullImageRequest: %v", request)
	resp, err := c.imageClient.PullImage(context.Background(), request)
	log.Debugf("PullImageResponse: %v", resp)
	return err
}

func (c *Client) ContainerExists(containerName string) (containers.Container, bool) {
	container, err := c.condClient.ContainerService().Get(c.ctx, containerName)
	if err != nil {
		return container, false
	}
	// Check whether the mirror warehouse already exists
	if len(container.Image) > 0 {
		return container, true
	}
	return container, false

}

//func (c *Client) Push(image ImageRef) (readCloser io.ReadCloser, err error) {
//	named, err := refdocker.ParseDockerRef(image.Image)
//	if err != nil {
//		return nil, err
//	}
//	// 默认不跳过仓库身份验证
//	insecure := false
//
//	ref := named.String()
//	refDomain := refdocker.Domain(named)
//
//	if image.Password == "" || image.Username == "" {
//		insecure = true
//	}
//
//	singlePlatform := platforms.DefaultStrict()
//	singlePlatformRef := ref
//	singlePlatformImg, err := converter.Convert(c.ctx, c.condClient, singlePlatformRef, ref,
//		converter.WithPlatform(singlePlatform))
//	if err != nil {
//		return nil, errors.Wrapf(err, "failed to create a tmp single-platform image %q", singlePlatformRef)
//	}
//
//	defer c.condClient.ImageService().Delete(context.TODO(), singlePlatformImg.Name)
//	logrus.Infof("pushing as a single-platform image (%s, %s)", singlePlatformImg.Target.MediaType, singlePlatformImg.Target.Digest)
//
//	pushFunc := func(r remotes.Resolver) error {
//		return push.Push(c.ctx, c.condClient, r, os.Stdout, singlePlatformRef, ref, singlePlatform, true)
//	}
//	//var dOpts []dockerconfigresolver.Opt
//	//if insecure {
//	//	logrus.Warnf("skipping verifying HTTPS certs for %q", refDomain)
//	//	dOpts = append(dOpts, dockerconfigresolver.WithSkipVerifyCerts(true))
//	//}
//	var dOpts []Opt
//	if insecure {
//		logrus.Warnf("skipping verifying HTTPS certs for %q", refDomain)
//		dOpts = append(dOpts, WithSkipVerifyCerts(true))
//	}
//	//resolver, err := dockerconfigresolver.New(refDomain, dOpts...)
//	resolver, err := New(refDomain, image.Username, image.Password, dOpts...)
//	if err != nil {
//		return nil, err
//	}
//	if err = pushFunc(resolver); err != nil {
//		if insecure {
//			logrus.WithError(err).Warnf("server %q does not seem to support HTTPS, falling back to plain HTTP", refDomain)
//			dOpts = append(dOpts, WithPlainHTTP(true))
//			resolver, err = New(refDomain, "", "", dOpts...)
//			if err != nil {
//				return nil, err
//			}
//			err := pushFunc(resolver)
//			if err != nil {
//				return nil, err
//			}
//
//		} else {
//			logrus.WithError(err).Errorf("server %q does not seem to support HTTPS", refDomain)
//			return nil, err
//		}
//	}
//	return nil, err
//}
//
//type opts struct {
//	plainHTTP       bool
//	skipVerifyCerts bool
//}
//
//// Opt for New
//type Opt func(*opts)
//
//// refHostname is like "docker.io".
//
//func New(refHostname, username, password string, optFuncs ...Opt) (remotes.Resolver, error) {
//	var o opts
//	for _, of := range optFuncs {
//		of(&o)
//	}
//	var authzOpts []docker.AuthorizerOpt
//	var insecureClient *http.Client
//	if o.skipVerifyCerts {
//		insecureClient = newInsecureClient()
//		authzOpts = append(authzOpts, docker.WithAuthClient(insecureClient))
//	}
//	if authCreds, err := NewAuthCreds(refHostname, username, password); err != nil {
//		return nil, err
//	} else {
//		authzOpts = append(authzOpts, docker.WithAuthCreds(authCreds))
//	}
//	authz := docker.NewDockerAuthorizer(authzOpts...)
//	plainHTTPFunc := docker.MatchLocalhost
//	if o.plainHTTP {
//		plainHTTPFunc = docker.MatchAllHosts
//	}
//	regOpts := []docker.RegistryOpt{
//		docker.WithAuthorizer(authz),
//		docker.WithPlainHTTP(plainHTTPFunc),
//	}
//	if o.skipVerifyCerts {
//		regOpts = append(regOpts, docker.WithClient(insecureClient))
//	}
//	resovlerOpts := docker.ResolverOptions{
//		Hosts: docker.ConfigureDefaultRegistries(regOpts...),
//	}
//	resolver := docker.NewResolver(resovlerOpts)
//	return resolver, nil
//}
//func newInsecureClient() *http.Client {
//	tr := &http.Transport{
//		TLSClientConfig: &tls.Config{
//			InsecureSkipVerify: true,
//		},
//	}
//	return &http.Client{
//		Transport: tr,
//	}
//}
//
//// AuthCreds is for docker.WithAuthCreds
//type AuthCreds func(string) (string, string, error)
//
//// AuthCreds can be nil.
//
//func NewAuthCreds(refHostname, username, password string) (AuthCreds, error) {
//	var credFunc AuthCreds
//	authConfigHostnames := []string{refHostname}
//	if refHostname == "docker.io" || refHostname == "registry-1.docker.io" {
//		// "docker.io" appears as ""https://index.docker.io/v1/" in ~/.docker/config.json .
//		// GetAuthConfig takes the hostname part as the argument: "index.docker.io"
//		authConfigHostnames = append([]string{"index.docker.io"}, refHostname)
//	}
//
//	for _, authConfigHostname := range authConfigHostnames {
//		// GetAuthConfig does not raise an error on ENOENT
//		ac := dockercliconfigtypes.AuthConfig{}
//
//		if authConfigHostname == refHostname {
//			ac.Username = username
//			ac.Password = password
//			ac.ServerAddress = refHostname
//			credFunc = func(credFuncArg string) (string, string, error) {
//				return ac.Username, ac.Password, nil
//			}
//			return credFunc, nil
//		}
//	}
//	// credsFunc can be nil here
//	return credFunc, nil
//}
//
//// WithSkipVerifyCerts skips verifying TLS certs
//func WithSkipVerifyCerts(b bool) Opt {
//	return func(o *opts) {
//		o.skipVerifyCerts = b
//	}
//}
//
//// WithPlainHTTP enables insecure plain HTTP
//func WithPlainHTTP(b bool) Opt {
//	return func(o *opts) {
//		o.plainHTTP = b
//	}
//}
