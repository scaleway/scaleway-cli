package vcr_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
)

// Test_cassetteMatcherBucketAddressing verifies that S3 interactions match
// regardless of the random bucket suffix, for both virtual hosted style and
// path style bucket addressing.
func Test_cassetteMatcherBucketAddressing(t *testing.T) {
	const (
		recordedBucketSuffix = "8445817190507446251"
		replayedBucketSuffix = "2710736218531698423"

		// Same body on both sides, mirroring a recorded CreateBucket request.
		createBucketBody = `<CreateBucketConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><LocationConstraint>fr-par</LocationConstraint></CreateBucketConfiguration>`
	)

	testCases := []struct {
		name         string
		method       string
		requestURL   string
		cassetteURL  string
		body         string
		cassetteBody string
		contentType  string
		expectMatch  bool
	}{
		{
			name:        "virtual hosted style bucket with a new random suffix",
			method:      http.MethodPut,
			requestURL:  "https://cli-test-bucket-create-" + replayedBucketSuffix + ".s3.fr-par.scw.cloud/",
			cassetteURL: "https://cli-test-bucket-create-" + recordedBucketSuffix + ".s3.fr-par.scw.cloud/",
			body:        createBucketBody,
			contentType: "application/xml",
			expectMatch: true,
		},
		{
			name:        "path style bucket with a new random suffix",
			method:      http.MethodPut,
			requestURL:  "https://s3.fr-par.scw.cloud/cli-test-bucket-create-" + replayedBucketSuffix + "?versioning=",
			cassetteURL: "https://s3.fr-par.scw.cloud/cli-test-bucket-create-" + recordedBucketSuffix + "?versioning=",
			body:        createBucketBody,
			contentType: "application/xml",
			expectMatch: true,
		},
		{
			name:        "path style object key with a new random suffix",
			method:      http.MethodGet,
			requestURL:  "https://s3.fr-par.scw.cloud/cli-test-bucket-get-" + replayedBucketSuffix + "/dir/object.txt",
			cassetteURL: "https://s3.fr-par.scw.cloud/cli-test-bucket-get-" + recordedBucketSuffix + "/dir/object.txt",
			expectMatch: true,
		},
		{
			name:        "path style bucket with a different bucket prefix",
			method:      http.MethodGet,
			requestURL:  "https://s3.fr-par.scw.cloud/cli-test-bucket-get-" + replayedBucketSuffix,
			cassetteURL: "https://s3.fr-par.scw.cloud/cli-test-bucket-create-" + recordedBucketSuffix,
			expectMatch: false,
		},
		{
			name:        "virtual hosted style request against a path style recording",
			method:      http.MethodPut,
			requestURL:  "https://cli-test-bucket-create-" + replayedBucketSuffix + ".s3.fr-par.scw.cloud/",
			cassetteURL: "https://s3.fr-par.scw.cloud/cli-test-bucket-create-" + recordedBucketSuffix,
			body:        createBucketBody,
			contentType: "application/xml",
			expectMatch: false,
		},
		{
			// Non-XML bodies (bucket policies) carry the full bucket name with
			// its random suffix: they must be genericized through the bucket
			// extracted from the unstripped request path.
			name:         "path style bucket policy body with a new random suffix",
			method:       http.MethodPut,
			requestURL:   "https://s3.fr-par.scw.cloud/cli-test-bucket-policy-" + replayedBucketSuffix + "?policy=",
			cassetteURL:  "https://s3.fr-par.scw.cloud/cli-test-bucket-policy-" + recordedBucketSuffix + "?policy=",
			body:         `{"bucket": "cli-test-bucket-policy-` + replayedBucketSuffix + `"}`,
			cassetteBody: `{"bucket": "cli-test-bucket-policy-` + recordedBucketSuffix + `"}`,
			contentType:  "application/json",
			expectMatch:  true,
		},
		{
			name:         "virtual hosted style bucket policy body with a new random suffix",
			method:       http.MethodPut,
			requestURL:   "https://cli-test-bucket-policy-" + replayedBucketSuffix + ".s3.fr-par.scw.cloud/?policy=",
			cassetteURL:  "https://cli-test-bucket-policy-" + recordedBucketSuffix + ".s3.fr-par.scw.cloud/?policy=",
			body:         `{"bucket": "cli-test-bucket-policy-` + replayedBucketSuffix + `"}`,
			cassetteBody: `{"bucket": "cli-test-bucket-policy-` + recordedBucketSuffix + `"}`,
			contentType:  "application/json",
			expectMatch:  true,
		},
		{
			// The bucket segment carries regex metacharacters: the body matcher
			// must quote it instead of panicking on regexp.MustCompile.
			name:         "path style bucket with regex metacharacters and a new random suffix",
			method:       http.MethodPut,
			requestURL:   "https://s3.fr-par.scw.cloud/bad(bucket-" + replayedBucketSuffix + "?policy=",
			cassetteURL:  "https://s3.fr-par.scw.cloud/bad(bucket-" + recordedBucketSuffix + "?policy=",
			body:         `{"bucket": "bad(bucket-` + replayedBucketSuffix + `"}`,
			cassetteBody: `{"bucket": "bad(bucket-` + recordedBucketSuffix + `"}`,
			contentType:  "application/json",
			expectMatch:  true,
		},
		{
			name:        "list buckets on the bare S3 endpoint",
			method:      http.MethodGet,
			requestURL:  "https://s3.fr-par.scw.cloud/",
			cassetteURL: "https://s3.fr-par.scw.cloud/",
			expectMatch: true,
		},
		{
			name:        "non S3 request on a different path",
			method:      http.MethodGet,
			requestURL:  "https://api.scaleway.com/account/v2/projects",
			cassetteURL: "https://api.scaleway.com/account/v2/users",
			expectMatch: false,
		},
		{
			name:        "invalid cassette URL",
			method:      http.MethodGet,
			requestURL:  "https://api.scaleway.com/account/v2/projects",
			cassetteURL: "http://[::1",
			expectMatch: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request, err := http.NewRequest(tc.method, tc.requestURL, strings.NewReader(tc.body))
			require.NoError(t, err)
			if tc.contentType != "" {
				request.Header.Set("Content-Type", tc.contentType)
			}

			cassetteBody := tc.body
			if tc.cassetteBody != "" {
				cassetteBody = tc.cassetteBody
			}

			recorded := cassette.Request{
				Method: tc.method,
				URL:    tc.cassetteURL,
				Body:   cassetteBody,
			}

			assert.Equal(t, tc.expectMatch, vcr.CassetteMatcher(request, recorded))
		})
	}
}
