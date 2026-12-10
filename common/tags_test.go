// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestEC2Tags_SplitSharedTags(t *testing.T) {
	tag := func(k, v string) ec2types.Tag {
		return ec2types.Tag{Key: aws.String(k), Value: aws.String(v)}
	}
	tags := EC2Tags{
		tag("Name", "my-ami"),
		tag("ec2:SharedTag/team", "platform"),
		tag("ec2:sharedtag/lower", "not-shared"),
		tag("owner:ec2:SharedTag/x", "not-shared"),
		tag("ec2:SharedTag/env", "prod"),
	}

	shared, other := tags.SplitSharedTags()

	wantShared := EC2Tags{tag("ec2:SharedTag/team", "platform"), tag("ec2:SharedTag/env", "prod")}
	wantOther := EC2Tags{tag("Name", "my-ami"), tag("ec2:sharedtag/lower", "not-shared"), tag("owner:ec2:SharedTag/x", "not-shared")}

	opts := cmpopts.IgnoreUnexported(ec2types.Tag{})
	if diff := cmp.Diff(wantShared, shared, opts); diff != "" {
		t.Errorf("shared tags mismatch between computed and expected (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantOther, other, opts); diff != "" {
		t.Errorf("other tags mismatch between computed and expected (-want +got):\n%s", diff)
	}

	shared, other = EC2Tags{tag("Name", "x")}.SplitSharedTags()
	if len(shared) != 0 || len(other) != 1 {
		t.Errorf("expected no shared tags and one other tag, got %d shared, %d other", len(shared), len(other))
	}
}
