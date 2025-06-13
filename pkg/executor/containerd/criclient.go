package containerd

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	pb "k8s.io/cri-api/pkg/apis/runtime/v1"

	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

const (
	// unixProtocol is the network protocol of unix socket.
	unixProtocol = "unix"
)

var (
	// Timeout  of connecting to server (default: 10s)
	Timeout                 = 10 * time.Second
	defaultRuntimeEndpoints = []string{"unix:///var/run/dockershim.sock", "unix:///run/containerd/containerd.sock", "unix:///run/crio/crio.sock"}
)

func getRuntimeClient(runtimeEndpoint string) (pb.RuntimeServiceClient, *grpc.ClientConn, error) {
	// Set up a connection to the server.
	conn, err := getRuntimeClientConnection(runtimeEndpoint)
	if err != nil {
		return nil, nil, errors.Wrap(err, "connect")
	}
	runtimeClient := pb.NewRuntimeServiceClient(conn)
	return runtimeClient, conn, nil
}

func getRuntimeClientConnection(runtimeEndpoint string) (*grpc.ClientConn, error) {
	log.Debug("get runtime connection")
	// If no EP set then use the default endpoint types
	if runtimeEndpoint == "" {
		log.Warnf("runtime connect using default endpoints: %v. "+
			"As the default settings are now deprecated, you should set the "+
			"endpoint instead.", defaultRuntimeEndpoints)
		log.Debug("Note that performance maybe affected as each default " +
			"connection attempt takes n-seconds to complete before timing out " +
			"and going to the next in sequence.")
		return getConnection(defaultRuntimeEndpoints)
	}
	return getConnection([]string{runtimeEndpoint})
}

func getImageClient(imageEndpoint string) (pb.ImageServiceClient, *grpc.ClientConn, error) {
	// Set up a connection to the server.
	conn, err := getImageClientConnection(imageEndpoint)
	if err != nil {
		return nil, nil, errors.Wrap(err, "connect")
	}
	imageClient := pb.NewImageServiceClient(conn)
	return imageClient, conn, nil
}

func getImageClientConnection(imageEndpoint string) (*grpc.ClientConn, error) {

	log.Debugf("get image connection")
	// If no EP set then use the default endpoint types
	if imageEndpoint == "" {
		log.Warnf("image connect using default endpoints: %v. "+
			"As the default settings are now deprecated, you should set the "+
			"endpoint instead.", defaultRuntimeEndpoints)
		log.Debug("Note that performance maybe affected as each default " +
			"connection attempt takes n-seconds to complete before timing out " +
			"and going to the next in sequence.")
		return getConnection(defaultRuntimeEndpoints)
	}
	return getConnection([]string{imageEndpoint})
}

func getConnection(endPoints []string) (*grpc.ClientConn, error) {
	if endPoints == nil || len(endPoints) == 0 {
		return nil, fmt.Errorf("endpoint is not set")
	}
	var conn *grpc.ClientConn
	endPointsLen := len(endPoints)
	// Traverse the endpoints and try to connect, if one fails, try the next one.
	for indx, endPoint := range endPoints {
		log.Debugf("connect using endpoint '%s' with '%s' timeout", endPoint, Timeout)
		addr, dialer, err := GetAddressAndDialer(endPoint)
		if err != nil {
			if indx == endPointsLen-1 {
				return nil, err
			}
			log.Error(err)
			continue
		}
		conn, err = grpc.Dial(addr, grpc.WithInsecure(), grpc.WithBlock(), grpc.WithTimeout(Timeout), grpc.WithContextDialer(dialer))
		if err != nil {
			errMsg := errors.Wrapf(err, "connect endpoint '%s', make sure you are running as root and the endpoint has been started", endPoint)
			if indx == endPointsLen-1 {
				return nil, errMsg
			}
			log.Error(errMsg)
		} else {
			log.Debugf("connected successfully using endpoint: %s", endPoint)
			break
		}
	}
	return conn, nil
}

// GetAddressAndDialer returns the address parsed from the given endpoint and a context dialer.
func GetAddressAndDialer(endpoint string) (string, func(ctx context.Context, addr string) (net.Conn, error), error) {
	protocol, addr, err := parseEndpointWithFallbackProtocol(endpoint, unixProtocol)
	if err != nil {
		return "", nil, err
	}
	// If the protocol is not unix, return an error.
	if protocol != unixProtocol {
		return "", nil, fmt.Errorf("only support unix socket endpoint")
	}

	return addr, dial, nil
}

// dial is a context dialer for unix sockets.
func dial(ctx context.Context, addr string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, unixProtocol, addr)
}

func parseEndpointWithFallbackProtocol(endpoint string, fallbackProtocol string) (protocol string, addr string, err error) {
	protocol, addr, err = parseEndpoint(endpoint)
	if err != nil && protocol == "" {
		fallbackEndpoint := fallbackProtocol + "://" + endpoint
		// Parse the endpoint with the fallback protocol.
		protocol, addr, err = parseEndpoint(fallbackEndpoint)
		if err == nil {
			log.Infof("Using this endpoint is deprecated, please consider using full URL format endpoint %s URL %s", endpoint, fallbackEndpoint)
		}
	}
	return
}

func parseEndpoint(endpoint string) (string, string, error) {
	ul, err := url.Parse(endpoint)
	if err != nil {
		return "", "", err
	}
	// Handle different endpoint schemes.
	switch ul.Scheme {
	case "tcp":
		return "tcp", ul.Host, nil

	case "unix":
		return "unix", ul.Path, nil

	case "":
		return "", "", fmt.Errorf("using %q as endpoint is deprecated, please consider using full url format", endpoint)

	default:
		return ul.Scheme, "", fmt.Errorf("protocol %q not supported", ul.Scheme)
	}
}
