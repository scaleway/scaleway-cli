package object

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func Test_CountBucketObjectsAcrossPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		query := r.URL.Query()
		switch {
		case query.Get("list-type") == "2":
			switch query.Get("continuation-token") {
			case "":
				fmt.Fprint(w, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>page-two</NextContinuationToken><Contents><Key>first</Key><Size>5</Size></Contents></ListBucketResult>`)
			case "page-two":
				fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>second</Key><Size>7</Size></Contents></ListBucketResult>`)
			default:
				http.Error(w, "unexpected continuation token", http.StatusBadRequest)
			}
		case query.Has("uploads"):
			fmt.Fprint(w, `<ListMultipartUploadsResult><IsTruncated>false</IsTruncated></ListMultipartUploadsResult>`)
		default:
			http.Error(w, "unexpected S3 request", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := s3.NewFromConfig(aws.Config{
		Region:      "fr-par",
		Credentials: aws.AnonymousCredentials{},
		HTTPClient:  server.Client(),
	}, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(server.URL)
		options.UsePathStyle = true
	})

	objects, parts, size, err := countBucketObjects(t.Context(), client, "test-bucket")
	if err != nil {
		t.Fatal(err)
	}
	if objects != 2 || parts != 0 || size != 12 {
		t.Fatalf("got %d objects, %d parts, %d bytes; want 2 objects, 0 parts, 12 bytes", objects, parts, size)
	}
}
