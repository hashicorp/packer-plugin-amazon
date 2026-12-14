// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package ebs

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/hashicorp/go-multierror"
	awscommon "github.com/hashicorp/packer-plugin-amazon/common"
	amazon_acc "github.com/hashicorp/packer-plugin-amazon/common/acceptance"
	"github.com/hashicorp/packer-plugin-sdk/acctest"
)

type TFBuilder struct {
	Type         string            `json:"type"`
	Region       string            `json:"region"`
	SourceAmi    string            `json:"source_ami"`
	InstanceType string            `json:"instance_type"`
	SshUsername  string            `json:"ssh_username"`
	AmiName      string            `json:"ami_name"`
	Tags         map[string]string `json:"tags"`
	SnapshotTags map[string]string `json:"snapshot_tags"`
}

type TFConfig struct {
	Builders []TFBuilder `json:"builders"`
}

func TestAccBuilder_EbsTagsBasic(t *testing.T) {
	t.Parallel()
	ami := amazon_acc.AMIHelper{
		Region: "us-east-1",
		Name:   fmt.Sprintf("packer-tags-acc-testing %d", time.Now().Unix()),
	}
	testCase := &acctest.PluginTestCase{
		Name:     "amazon-ebs_tags_test",
		Template: fmt.Sprintf(testBuilderTagsAccBasic, ami.Name),
		Teardown: func() error {
			return ami.CleanUpAmi()
		},
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			if buildCommand.ProcessState != nil {
				if buildCommand.ProcessState.ExitCode() != 0 {
					return fmt.Errorf("Bad exit code. Logfile: %s", logfile)
				}
			}
			return checkTags(ami)
		},
	}
	acctest.TestPlugin(t, testCase)
}

func checkTags(ami amazon_acc.AMIHelper) error {
	images, err := ami.GetAmi()
	if err != nil || len(images) == 0 {
		return fmt.Errorf("failed to find ami %s at region %s", ami.Name, ami.Region)
	}
	ctx := context.TODO()
	config := TFConfig{}
	_ = json.Unmarshal([]byte(testBuilderTagsAccBasic), &config)
	tags := config.Builders[0].Tags
	snapshotTags := config.Builders[0].SnapshotTags

	// Describe the image, get block devices with a snapshot
	ec2Client, _ := testEC2Conn("us-east-1")
	imageResp, err := ec2Client.DescribeImages(ctx, &ec2.DescribeImagesInput{
		ImageIds: []string{*images[0].ImageId},
	})

	if err != nil {
		return fmt.Errorf("Error retrieving details for AMI Artifact (%s) in Tags Test: %s", ami.Name, err)
	}

	if len(imageResp.Images) == 0 {
		return fmt.Errorf("No images found for AMI Artifact (%s) in Tags Test: %s", ami.Name, err)
	}

	image := imageResp.Images[0]

	// Check only those with a Snapshot ID, i.e. not Ephemeral
	var snapshots []string
	for _, device := range image.BlockDeviceMappings {
		if device.Ebs != nil && device.Ebs.SnapshotId != nil {
			snapshots = append(snapshots, *device.Ebs.SnapshotId)
		}
	}

	// Grab matching snapshot info
	resp, err := ec2Client.DescribeSnapshots(ctx, &ec2.DescribeSnapshotsInput{
		SnapshotIds: snapshots,
	})

	if err != nil {
		return fmt.Errorf("Error retrieving Snapshots for AMI Artifact (%s) in Tags Test: %s", ami.Name, err)
	}

	if len(resp.Snapshots) == 0 {
		return fmt.Errorf("No Snapshots found for AMI Artifact (%s) in Tags Test", ami.Name)
	}

	// Grab the snapshots, check the tags
	for _, s := range resp.Snapshots {
		expected := len(tags)
		for _, t := range s.Tags {
			for key, value := range tags {
				if val, ok := snapshotTags[key]; ok && val == *t.Value {
					expected--
				} else if key == *t.Key && value == *t.Value {
					expected--
				}
			}
		}

		if expected > 0 {
			return fmt.Errorf("Not all tags found")
		}
	}

	return nil
}

const testBuilderTagsAccBasic = `
{
  "builders": [
    {
      "type": "amazon-ebs",
      "region": "us-east-1",
      "source_ami": "ami-9eaa1cf6",
      "instance_type": "t2.micro",
      "ssh_username": "ubuntu",
      "ami_name": "%s",
      "tags": {
        "OS_Version": "Ubuntu",
        "Release": "Latest",
        "Name": "Bleep"
      },
      "snapshot_tags": {
        "Name": "Foobar"
      }
    }
  ]
}
`

func TestAccBuilder_EbsSharedTags(t *testing.T) {
	t.Parallel()
	amiName := fmt.Sprintf("packer-test-builder-shared-tags-%d", time.Now().Unix())
	amis := []amazon_acc.AMIHelper{
		{Region: "us-east-1", Name: amiName},
		{Region: "us-west-1", Name: amiName},
	}

	expectedAMITags := map[string]string{
		"Name":                       "packer-shared-tags-ami",
		"team":                       "platform",
		"ec2:SharedTag/status":       "approved",
		"ec2:SharedTag/build_region": "us-east-1",
	}
	// Ordinary tags must still reach the snapshots and `snapshot_tags` must
	// still override them when shared tags are present.
	expectedSnapshotTags := map[string]string{
		"Name": "packer-shared-tags-snapshot",
		"team": "platform",
	}

	testCase := &acctest.PluginTestCase{
		Name:     "amazon-ebs_shared_tags_test",
		Template: fmt.Sprintf(testBuilderSharedTags, amiName),
		Teardown: func() error {
			for _, ami := range amis {
				if err := ami.CleanUpAmi(); err != nil {
					t.Logf("ami %s cleanup failed in %s: %s", ami.Name, ami.Region, err)
				}
			}
			return nil
		},
		Check: func(buildCommand *exec.Cmd, logfile string) error {
			if buildCommand.ProcessState != nil {
				if buildCommand.ProcessState.ExitCode() != 0 {
					return fmt.Errorf("Bad exit code. Logfile: %s", logfile)
				}
			}

			var result error
			for _, ami := range amis {
				if err := checkAMITags(ami, expectedAMITags); err != nil {
					result = multierror.Append(result, err)
				}
				if err := checkAMISnapshotTags(ami, expectedSnapshotTags); err != nil {
					result = multierror.Append(result, err)
				}
			}
			return result
		},
	}
	acctest.TestPlugin(t, testCase)
}

func checkAMISnapshotTags(ami amazon_acc.AMIHelper, expected map[string]string) error {
	images, err := ami.GetAmi()
	if err != nil || len(images) == 0 {
		return fmt.Errorf("failed to find ami %s at region %s", ami.Name, ami.Region)
	}
	amiNameRegion := fmt.Sprintf("%s/%s", ami.Region, ami.Name)

	var snapshotIDs []string
	for _, device := range images[0].BlockDeviceMappings {
		if device.Ebs != nil && device.Ebs.SnapshotId != nil {
			snapshotIDs = append(snapshotIDs, *device.Ebs.SnapshotId)
		}
	}
	if len(snapshotIDs) == 0 {
		return fmt.Errorf("no EBS snapshots found for AMI %q", amiNameRegion)
	}

	ec2Client, err := testEC2Conn(ami.Region)
	if err != nil {
		return fmt.Errorf("failed to create EC2 connection: %w", err)
	}
	resp, err := ec2Client.DescribeSnapshots(context.TODO(), &ec2.DescribeSnapshotsInput{
		SnapshotIds: snapshotIDs,
	})
	if err != nil {
		return fmt.Errorf("failed to describe snapshots of AMI %q: %s", amiNameRegion, err)
	}
	if len(resp.Snapshots) != len(snapshotIDs) {
		return fmt.Errorf("expected %d snapshots for AMI %q, got %d", len(snapshotIDs), amiNameRegion, len(resp.Snapshots))
	}

	var errs error
	for _, snapshot := range resp.Snapshots {
		snapshotID := aws.ToString(snapshot.SnapshotId)
		tags := map[string]string{}
		for _, tag := range snapshot.Tags {
			key := aws.ToString(tag.Key)
			if strings.HasPrefix(key, awscommon.SharedTagPrefix) {
				errs = multierror.Append(errs, fmt.Errorf("snapshot %s of AMI %q has shared tag %q",
					snapshotID, amiNameRegion, key))
			}
			tags[key] = aws.ToString(tag.Value)
		}
		for key, value := range expected {
			got, ok := tags[key]
			if !ok {
				errs = multierror.Append(errs, fmt.Errorf("tag %q not found on snapshot %s of AMI %q",
					key, snapshotID, amiNameRegion))
			} else if got != value {
				errs = multierror.Append(errs, fmt.Errorf("wrong value for tag %q on snapshot %s of AMI %q, expected %q, got %q",
					key, snapshotID, amiNameRegion, value, got))
			}
		}
	}
	return errs
}

const testBuilderSharedTags = `
source "amazon-ebs" "test" {
	region        = "us-east-1"
` + hcBaseSourceAMIFilter + `
	instance_type = "m3.medium"
	ami_name      = "%s"
	communicator  = "ssh"
	ssh_username  = "ubuntu"
	ami_regions   = ["us-west-1"]

	tags = {
		"Name"                       = "packer-shared-tags-ami"
		"team"                       = "platform"
		"ec2:SharedTag/status"       = "approved"
		"ec2:SharedTag/build_region" = "{{ .BuildRegion }}"
	}

	snapshot_tags = {
		"Name" = "packer-shared-tags-snapshot"
	}
}

build {
	sources = ["source.amazon-ebs.test"]
}
`
