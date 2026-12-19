package redis_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/redis/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpc/v2"
	"github.com/scaleway/scaleway-cli/v2/internal/testshared"
	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	redisSDK "github.com/scaleway/scaleway-sdk-go/api/redis/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	redisTestVersion = "8.6.6"
	baseCommand      = "scw redis cluster create --wait name=%s version=" + redisTestVersion + " node-type=RED1-micro user-name=admin password=P@sSw0Rd "
	serviceIPsA      = "172.16.4.1/22"
	serviceIPsB      = "10.16.4.1/22"
	metaNamePNA      = "PrivateNetworkA"
	metaNamePNB      = "PrivateNetworkB"
)

// The private networks and the clusters created by the positive create
// tests below are shared resources (see internal/testshared): each one is
// provisioned once per test binary. The create tests run the create
// command of their resource as the test command, served from the capture,
// so a variant's cluster is created once and destroyed by its own test
// (it is its only consumer). The private networks are consumed by several
// tests and destroyed by the last one.
//
// The create commands are the exact commands of the tests before the
// sharing, so the recorded cassettes replay unchanged.
var (
	sharedPrivateNetworkA = testshared.NewResource(
		"redis/v1/private-network-a",
		metaNamePNA,
		"scw vpc private-network create",
		fmt.Sprintf("scw vpc private-network delete {{ .%s.ID }}", metaNamePNA),
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/vpc/",
			URLSuffix:   "/private-networks",
		},
	)
	sharedPrivateNetworkB = testshared.NewResource(
		"redis/v1/private-network-b",
		metaNamePNB,
		"scw vpc private-network create",
		fmt.Sprintf("scw vpc private-network delete {{ .%s.ID }}", metaNamePNB),
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/vpc/",
			URLSuffix:   "/private-networks",
		},
	)

	sharedPwdGenCluster = testshared.NewResource(
		"redis/v1/cluster-create/password-generator",
		"Cluster",
		"scw redis cluster create --wait name=cli-pwd-gen2 version="+redisTestVersion+
			" node-type=RED1-micro user-name=admin",
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedPublicCluster = testshared.NewResource(
		"redis/v1/cluster-create/public-endpoint",
		"Cluster",
		fmt.Sprintf(strings.TrimSpace(baseCommand), "1-pub-endpoint"),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedStaticOneCluster = testshared.NewResource(
		"redis/v1/cluster-create/static-endpoint-1",
		"Cluster",
		fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.id={{ .%s.ID }} endpoints.0.private-network.service-ips.0=%s",
			"1-static-priv-endpoint", metaNamePNA, serviceIPsA),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedStaticTwoCluster = testshared.NewResource(
		"redis/v1/cluster-create/static-endpoint-2",
		"Cluster",
		fmt.Sprintf(
			"scw redis cluster create --wait name=%s version="+redisTestVersion+" node-type=RED1-micro user-name=admin password=P@sSw0Rd --wait "+
				"endpoints.0.private-network.id={{ .%s.ID }} endpoints.0.private-network.service-ips.0=%s "+
				"endpoints.1.private-network.id={{ .%s.ID }} endpoints.1.private-network.service-ips.0=%s",
			"2-static-priv-endpoints",
			metaNamePNA,
			serviceIPsA,
			metaNamePNB,
			serviceIPsB,
		),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedIPAMOneCluster = testshared.NewResource(
		"redis/v1/cluster-create/ipam-endpoint-1",
		"Cluster",
		fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.enable-ipam=true endpoints.0.private-network.id={{ .%s.ID }}",
			"1-ipam-priv-endpoint", metaNamePNA),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedIPAMTwoCluster = testshared.NewResource(
		"redis/v1/cluster-create/ipam-endpoint-2",
		"Cluster",
		fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.enable-ipam=true endpoints.0.private-network.id={{ .%s.ID }} "+
			"endpoints.1.private-network.enable-ipam=true endpoints.1.private-network.id={{ .%s.ID }}",
			"2-ipam-priv-endpoints", metaNamePNA, metaNamePNB),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
	sharedIPAMStaticCluster = testshared.NewResource(
		"redis/v1/cluster-create/ipam-static-endpoints",
		"Cluster",
		fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.id={{ .%s.ID }} endpoints.0.private-network.enable-ipam=true "+
			"endpoints.1.private-network.id={{ .%s.ID }} endpoints.1.private-network.service-ips.0=%s",
			"1-ipam-1-static-priv-endpoints", metaNamePNA, metaNamePNB, serviceIPsB),
		"scw redis cluster delete {{ .Cluster.ID }} --wait",
		vcr.CreateRequestRule{
			Method:      http.MethodPost,
			URLContains: "/redis/",
			URLSuffix:   "/clusters",
		},
	)
)

func Test_PasswordGenerator(t *testing.T) {
	(&testshared.CreateVariant{
		Name:     "Create cluster",
		Commands: redis.GetCommands(),
		Resource: sharedPwdGenCluster,
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				result, ok := ctx.Result.(redis.ClusterResult)
				require.True(t, ok)
				require.NotEmpty(t, result.Password)
			},
		),
	}).Run(t)
}

func Test_Endpoints(t *testing.T) {
	cmds := redis.GetCommands()
	cmds.Merge(vpc.GetCommands())

	variants := []*testshared.CreateVariant{
		{
			Name:     "Single public endpoint",
			Commands: redis.GetCommands(),
			Resource: sharedPublicCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						result := ctx.Result.(redis.ClusterResult)
						assert.Empty(t, result.Password)
						checkEndpoints(t, result.Endpoints, 1, 0, 0)
					}
				},
			),
		},
		{
			Name:     "Single static private endpoint",
			Commands: cmds,
			Aux:      []*testshared.Resource{sharedPrivateNetworkA},
			Resource: sharedStaticOneCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						endpoints := ctx.Result.(redis.ClusterResult).Endpoints
						checkEndpoints(t, endpoints, 0, 1, 0)
					}
				},
			),
		},
		{
			Name:     "Two static private endpoints",
			Commands: cmds,
			Aux:      []*testshared.Resource{sharedPrivateNetworkA, sharedPrivateNetworkB},
			Resource: sharedStaticTwoCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						endpoints := ctx.Result.(redis.ClusterResult).Endpoints
						checkEndpoints(t, endpoints, 0, 2, 0)
					}
				},
			),
		},
	}

	for _, variant := range variants {
		variant.Run(t)
	}
}

func Test_IpamConfig(t *testing.T) {
	cmds := redis.GetCommands()
	cmds.Merge(vpc.GetCommands())

	variants := []*testshared.CreateVariant{
		{
			Name:     "Single IPAM private endpoint",
			Commands: cmds,
			Aux:      []*testshared.Resource{sharedPrivateNetworkA},
			Resource: sharedIPAMOneCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						endpoints := ctx.Result.(redis.ClusterResult).Endpoints
						checkEndpoints(t, endpoints, 0, 0, 1)
					}
				},
			),
		},
		{
			Name:     "Two IPAM private endpoints",
			Commands: cmds,
			Aux:      []*testshared.Resource{sharedPrivateNetworkA, sharedPrivateNetworkB},
			Resource: sharedIPAMTwoCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						endpoints := ctx.Result.(redis.ClusterResult).Endpoints
						checkEndpoints(t, endpoints, 0, 0, 2)
					}
				},
			),
		},
		{
			Name:     "Both IPAM and Static private endpoints",
			Commands: cmds,
			Aux:      []*testshared.Resource{sharedPrivateNetworkA, sharedPrivateNetworkB},
			Resource: sharedIPAMStaticCluster,
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					if ctx.Result != nil {
						endpoints := ctx.Result.(redis.ClusterResult).Endpoints
						checkEndpoints(t, endpoints, 0, 1, 1)
					}
				},
			),
		},
	}

	for _, variant := range variants {
		variant.Run(t)
	}
}

func Test_EndpointsEdgeCases(t *testing.T) {
	cmds := redis.GetCommands()
	cmds.Merge(vpc.GetCommands())
	expectedError := "You must specify an ipam_config or a service_ips"

	t.Run("Private endpoint with both attributes set", core.Test(&core.TestConfig{
		Commands:   cmds,
		BeforeFunc: core.ExecStoreBeforeCmd(metaNamePNA, "scw vpc private-network create"),
		Cmd: fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.id={{ .%s.ID }} "+
			"endpoints.0.private-network.enable-ipam=true "+
			"endpoints.0.private-network.service-ips.0=%s",
			"private-endpoint-both", metaNamePNA, serviceIPsA),
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.Contains(t, ctx.Err.Error(), expectedError)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deletePrivateNetwork(metaNamePNA),
		),
	}))

	t.Run("Private endpoint with none set", core.Test(&core.TestConfig{
		Commands:   cmds,
		BeforeFunc: core.ExecStoreBeforeCmd(metaNamePNA, "scw vpc private-network create"),
		Cmd: fmt.Sprintf(baseCommand+
			"endpoints.0.private-network.id={{ .%s.ID }}",
			"private-endpoint-both", metaNamePNA),
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.Contains(t, ctx.Err.Error(), expectedError)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deletePrivateNetwork(metaNamePNA),
		),
	}))
}

func deletePrivateNetwork(metaName string) core.AfterFunc {
	return core.ExecAfterCmd(fmt.Sprintf("scw vpc private-network delete {{ .%s.ID }}", metaName))
}

func checkEndpoints(
	t *testing.T,
	endpoints []*redisSDK.Endpoint,
	nbExpectedPub, nbExpectedPrivStatic, nbExpectedPrivIpam int,
) {
	t.Helper()
	expectedEndpoints := map[string]int{
		"public":         nbExpectedPub,
		"private-static": nbExpectedPrivStatic,
		"private-ipam":   nbExpectedPrivIpam,
	}
	for _, endpoint := range endpoints {
		switch {
		case endpoint.PrivateNetwork == nil:
			expectedEndpoints["public"]--
		case endpoint.PrivateNetwork.ProvisioningMode == redisSDK.PrivateNetworkProvisioningModeStatic:
			expectedEndpoints["private-static"]--
		case endpoint.PrivateNetwork.ProvisioningMode == redisSDK.PrivateNetworkProvisioningModeIpam:
			expectedEndpoints["private-ipam"]--
		default:
			t.Error("unknown endpoint type")
		}
	}
	ok := true
	for _, nb := range expectedEndpoints {
		if nb != 0 {
			ok = false
		}
	}
	if ok == false {
		nbActualPub := nbExpectedPub - expectedEndpoints["public"]
		nbActualPrivStatic := nbExpectedPrivStatic - expectedEndpoints["private-static"]
		nbActualPrivIpam := nbExpectedPrivIpam - expectedEndpoints["private-ipam"]
		t.Errorf(
			"expected %d public endpoint(s), %d static private endpoint(s) and %d IPAM private endpoint(s), "+
				"got respectively %d, %d and %d",
			nbExpectedPub,
			nbExpectedPrivStatic,
			nbExpectedPrivIpam,
			nbActualPub,
			nbActualPrivStatic,
			nbActualPrivIpam,
		)
	}
}

func Test_CreateRequestZone(t *testing.T) {
	// During shell completion the embedded *redis.CreateClusterRequest is
	// nil (reflect.New leaves it unallocated); this must not panic.
	t.Run("Nil embedded request does not panic", func(t *testing.T) {
		require.Equal(t, scw.Zone(""), redis.CreateRequestZone(&redis.CreateClusterRequestCustom{}))
	})

	t.Run("Returns zone when embedded request is set", func(t *testing.T) {
		req := &redis.CreateClusterRequestCustom{
			CreateClusterRequest: &redisSDK.CreateClusterRequest{Zone: scw.ZoneFrPar1},
		}
		assert.Equal(t, scw.ZoneFrPar1, redis.CreateRequestZone(req))
	})
}
