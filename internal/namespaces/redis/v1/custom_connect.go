package redis

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"sync"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/connect"
	"github.com/scaleway/scaleway-cli/v2/internal/interactive"
	redisSDK "github.com/scaleway/scaleway-sdk-go/api/redis/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// defaultConnectTemplate renders the default redis-cli invocation: the
// endpoint, the TLS certificate (when TLS is enabled) and the cluster
// user. The password is not on the command line, where it would be visible
// in the process list: redis-cli picks it up from the REDISCLI_AUTH
// environment variable the connect command exports.
const defaultConnectTemplate = `redis-cli -h {{shellquote .Endpoint.Host}} -p {{.Endpoint.Port}}{{if .Cluster.TLSEnabled}} --tls --cacert {{shellquote .CACert}}{{end}} --user {{shellquote .Cluster.UserName}}`

type clusterConnectArgs struct {
	ClusterID      string
	Zone           scw.Zone
	Template       string
	Password       string
	PrivateNetwork bool
}

// endpoint is the connect address of a session, resolved lazily from the
// cluster's public endpoint (or the private one when private-network=true).
type endpoint struct {
	Host string
	Port uint32
}

// clusterConnectTemplateData is the template data for the connect command:
// the base connect values plus the redis cluster values.
type clusterConnectTemplateData struct {
	*connect.TemplateData
	ClusterID string
	Zone      scw.Zone
	// Password is the session password, resolved before rendering so that
	// templates can reference {{.Password}}.
	Password string

	cluster  *redisSDK.Cluster
	endpoint *endpoint
	certPath string
	// privateNetwork selects the private endpoint instead of the public one.
	privateNetwork bool

	client       *scw.Client
	clusterOnce  sync.Once
	clusterErr   error
	endpointOnce sync.Once
	endpointErr  error
	certOnce     sync.Once
	certErr      error
}

// Cluster returns the cluster, resolved lazily.
func (d *clusterConnectTemplateData) Cluster() (*redisSDK.Cluster, error) {
	d.clusterOnce.Do(func() {
		d.cluster, d.clusterErr = redisSDK.NewAPI(d.client).GetCluster(&redisSDK.GetClusterRequest{
			ClusterID: d.ClusterID,
			Zone:      d.Zone,
		})
	})

	return d.cluster, d.clusterErr
}

// Endpoint returns the connect address, resolved lazily from the cluster:
// the first IP and the port of the public endpoint, or of the attached
// private network endpoint when private-network=true.
func (d *clusterConnectTemplateData) Endpoint() (*endpoint, error) {
	d.endpointOnce.Do(func() {
		cluster, err := d.Cluster()
		if err != nil {
			d.endpoint, d.endpointErr = nil, err

			return
		}

		var selected *redisSDK.Endpoint
		if d.privateNetwork {
			selected, err = getPrivateEndpoint(cluster.Endpoints)
		} else {
			selected, err = getPublicEndpoint(cluster.Endpoints)
		}
		if err != nil {
			d.endpoint, d.endpointErr = nil, err

			return
		}
		if len(selected.IPs) == 0 {
			d.endpoint, d.endpointErr = nil, errors.New("endpoint has no IP addresses")
		}

		d.endpoint, d.endpointErr = &endpoint{
			Host: selected.IPs[0].String(),
			Port: selected.Port,
		}, nil
	})

	return d.endpoint, d.endpointErr
}

// CACert returns the path of the temporary file holding the cluster TLS
// certificate, downloaded on first use. It is empty when TLS is disabled;
// the connect command removes the file when it exits.
func (d *clusterConnectTemplateData) CACert() (string, error) {
	d.certOnce.Do(func() {
		d.certErr = d.downloadCertificate()
	})
	if d.certErr != nil {
		return "", d.certErr
	}

	return d.certPath, nil
}

// downloadCertificate downloads the cluster TLS certificate to d.certPath. The
// connect command removes the file when it exits, including a partially
// written file when writing fails.
func (d *clusterConnectTemplateData) downloadCertificate() error {
	cluster, err := d.Cluster()
	if err != nil {
		return err
	}
	if !cluster.TLSEnabled {
		return nil
	}

	certResp, err := redisSDK.NewAPI(d.client).GetClusterCertificate(
		&redisSDK.GetClusterCertificateRequest{
			Zone:      d.Zone,
			ClusterID: d.ClusterID,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to get certificate: %w", err)
	}

	certContent, err := io.ReadAll(certResp.Content)
	if err != nil {
		return fmt.Errorf("failed to read certificate content: %w", err)
	}

	// CreateTemp opens the file with O_EXCL, so the random name cannot be
	// pre-created or symlinked by another user in a shared /tmp (unlike a
	// predictable os.WriteFile target, which would allow TLS interception).
	certFile, err := os.CreateTemp("", fmt.Sprintf("scw-redis-%s-*.crt", d.ClusterID))
	if err != nil {
		return fmt.Errorf("failed to create temporary certificate: %w", err)
	}
	d.certPath = certFile.Name()
	if _, err := certFile.Write(certContent); err != nil {
		_ = certFile.Close()

		return fmt.Errorf("failed to write certificate: %w", err)
	}
	if err := certFile.Close(); err != nil {
		return fmt.Errorf("failed to close certificate: %w", err)
	}

	return nil
}

// buildDefaultArgs builds the argv for the default redis-cli invocation. The
// certificate path is placed directly in the argv, not rendered through a
// template, so shlex does not consume its Windows backslashes.
func (d *clusterConnectTemplateData) buildDefaultArgs() ([]string, error) {
	endpoint, err := d.Endpoint()
	if err != nil {
		return nil, err
	}
	cluster, err := d.Cluster()
	if err != nil {
		return nil, err
	}

	args := []string{
		"redis-cli",
		"-h", endpoint.Host,
		"-p", strconv.FormatUint(uint64(endpoint.Port), 10),
	}
	if cluster.TLSEnabled {
		certPath, err := d.CACert()
		if err != nil {
			return nil, err
		}
		args = append(args, "--tls", "--cacert", certPath)
	}
	args = append(args, "--user", cluster.UserName)

	return args, nil
}

func clusterConnectCommand() *core.Command {
	return &core.Command{
		Namespace: "redis",
		Resource:  "cluster",
		Verb:      "connect",
		Short:     `Connect to a Redis cluster using locally installed redis-cli, or a custom command via template`,
		Long: `Connect to a Redis cluster using locally installed redis-cli.

The command prompts for the password (unless password= is provided), downloads the cluster TLS certificate to a temporary file (removed when the command exits) when TLS is enabled, and connects to the cluster endpoint with redis-cli's -h/-p options.

The password is not on the command line, where it would be visible in the process list: it is exported to the connect command as the REDISCLI_AUTH environment variable (the standard redis-cli auth variable). Any REDISCLI_AUTH already set in the environment is replaced by it.

Use template to connect with a different tool instead. Its value (default: the redis-cli command below) is rendered as a Go text/template and the result is executed as the connect command.
Available variables:
{{.ClusterID}}, {{.Cluster}} (the cluster object, e.g. {{.Cluster.Name}}), {{.Endpoint}} (the resolved connect address: {{.Endpoint.Host}}, {{.Endpoint.Port}}), {{.Zone}}, {{.Password}}, {{.CACert}} (path to the temporary certificate), {{.Organization}} and {{.Project}}.
API-returned values are not quoted automatically: wrap them with the shellquote
function (e.g. {{shellquote .Cluster.Name}}) to keep each one a single argument.`,
		ArgsType: reflect.TypeFor[clusterConnectArgs](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:    "private-network",
				Short:   `Connect by the private network endpoint attached.`,
				Default: core.DefaultValueSetter("false"),
			},
			{
				Name:       "cluster-id",
				Short:      `UUID of the cluster`,
				Required:   true,
				Positional: true,
			},
			&core.ArgSpec{
				Name:    "template",
				Short:   `Command line to run instead of the default redis-cli one, as a Go text/template`,
				Default: core.DefaultValueSetter(defaultConnectTemplate),
			},
			{
				Name:      "password",
				Short:     `Password to connect with. If not provided, the user is prompted for it. Exported to the connect command as the REDISCLI_AUTH environment variable`,
				Sensitive: true,
			},
			core.ZoneArgSpec(),
		},
		Run: func(ctx context.Context, argsI any) (any, error) {
			args := argsI.(*clusterConnectArgs)

			// The password is exported to the child process as REDISCLI_AUTH,
			// the standard redis-cli auth environment variable, instead of
			// being passed on the command line where it would be visible in
			// the process list. It is resolved before rendering so templates
			// can reference {{.Password}}.
			password := args.Password
			if password == "" {
				var err error
				password, err = interactive.PromptPasswordWithConfig(
					ctx,
					&interactive.PromptPasswordConfig{
						Prompt: "Password",
					},
				)
				if err != nil {
					return nil, fmt.Errorf("failed to get password: %w", err)
				}
			}

			// The cluster, the endpoint and the certificate are resolved
			// lazily: the API is only called for the values the template
			// actually references (like Organization and Project).
			templateData := &clusterConnectTemplateData{
				TemplateData:   connect.NewTemplateData(ctx),
				ClusterID:      args.ClusterID,
				Zone:           args.Zone,
				privateNetwork: args.PrivateNetwork,
				Password:       password,
				client:         core.ExtractClient(ctx),
			}
			// Remove the temporary certificate, downloaded while rendering
			// the template, when the command exits.
			defer func() {
				if templateData.certPath == "" {
					return
				}
				if err := os.Remove(templateData.certPath); err != nil {
					core.ExtractLogger(ctx).Debugf("failed to remove certificate file: %v", err)
				}
			}()

			cmdArgs, err := connect.CommandArgs(
				args.Template,
				defaultConnectTemplate,
				templateData,
				templateData.buildDefaultArgs,
			)
			if err != nil {
				return nil, err
			}

			cmd := connect.Command(cmdArgs[0], cmdArgs[1:]...)
			// Drop any user REDISCLI_AUTH so the tool only sees this session's password.
			connect.SetEnv(cmd, "REDISCLI_AUTH", password)

			exitCode, err := connect.ExecCmd(ctx, cmd)
			if err != nil {
				return nil, err
			}
			if exitCode != 0 {
				return nil, &core.CliError{Empty: true, Code: exitCode}
			}

			return &core.SuccessResult{Empty: true}, nil
		},
		Examples: []*core.Example{
			{
				Short: "Connect to a Redis cluster",
				Raw:   `scw redis cluster connect 11111111-1111-1111-1111-111111111111`,
			},
			{
				Short: "Connect to a Redis cluster via private network",
				Raw:   `scw redis cluster connect 11111111-1111-1111-1111-111111111111 private-network=true`,
			},
			{
				Short: "Connect to a Redis cluster with a custom command",
				Raw:   `scw redis cluster connect 11111111-1111-1111-1111-111111111111 template="my-redis-tool --host {{shellquote .Endpoint.Host}}"`,
			},
		},
		ExcludeFromMCP: true,
	}
}
