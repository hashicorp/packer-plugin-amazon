// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"

	"github.com/hashicorp/packer-plugin-amazon/common/clients"
)

type describeImagesResponse struct {
	state ec2types.ImageState
	err   error
}

// describeImagesMock returns its responses in order and repeats the last one.
type describeImagesMock struct {
	clients.Ec2Client
	responses []describeImagesResponse
	calls     int
}

func (m *describeImagesMock) DescribeImages(_ context.Context, params *ec2.DescribeImagesInput, _ ...func(*ec2.Options)) (*ec2.DescribeImagesOutput, error) {
	r := m.responses[min(m.calls, len(m.responses)-1)]
	m.calls++
	// The waiter only gives up once some time has passed since its last poll.
	time.Sleep(time.Millisecond)
	if r.err != nil {
		return nil, r.err
	}
	return &ec2.DescribeImagesOutput{
		Images: []ec2types.Image{{ImageId: &params.ImageIds[0], State: r.state}},
	}, nil
}

func TestWaitUntilAMIAvailable(t *testing.T) {
	notFound := describeImagesResponse{err: &smithy.GenericAPIError{
		Code:    "InvalidAMIID.NotFound",
		Message: "The image id '[ami-12345]' does not exist",
	}}
	unauthorized := describeImagesResponse{err: &smithy.GenericAPIError{Code: "UnauthorizedOperation"}}
	pending := describeImagesResponse{state: ec2types.ImageStatePending}
	available := describeImagesResponse{state: ec2types.ImageStateAvailable}
	failed := describeImagesResponse{state: ec2types.ImageStateFailed}

	tests := []struct {
		name      string
		responses []describeImagesResponse
		wantCalls int // 0 skips the check
		wantErr   string
	}{
		{"available", []describeImagesResponse{available}, 1, ""},
		{"not found right after creation", []describeImagesResponse{notFound, notFound, pending, available}, 4, ""},
		{"not found after pending", []describeImagesResponse{pending, notFound, available}, 3, ""},
		{"never found", []describeImagesResponse{notFound}, 0, "exceeded max wait time"},
		{"other API error", []describeImagesResponse{unauthorized}, 1, "UnauthorizedOperation"},
		{"failed image", []describeImagesResponse{notFound, failed}, 2, "ResourceNotReady"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// synctest uses a fake clock, so the delays between polls take no time.
			synctest.Test(t, func(t *testing.T) {
				client := &describeImagesMock{responses: tt.responses}
				err := (&AWSPollingConfig{}).WaitUntilAMIAvailable(t.Context(), client, "ami-12345")

				if tt.wantErr == "" && err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
					t.Fatalf("expected an error containing %q, got: %v", tt.wantErr, err)
				}
				if tt.wantCalls != 0 && client.calls != tt.wantCalls {
					t.Fatalf("expected %d DescribeImages calls, got %d", tt.wantCalls, client.calls)
				}
			})
		})
	}
}
