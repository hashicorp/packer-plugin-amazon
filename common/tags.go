// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/packerbuilderdata"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"
)

// SharedTagPrefix is the key prefix of AMI tags that are visible to every
// account the AMI is shared with. AWS only supports these on images.
const SharedTagPrefix = "ec2:SharedTag/"

type TagMap map[string]string
type EC2Tags []ec2types.Tag

// SplitSharedTags separates tags whose key starts with SharedTagPrefix from
// the rest, since shared tags cannot be applied to non-image resources.
// Key validation is left to AWS.
func (t EC2Tags) SplitSharedTags() (shared EC2Tags, other EC2Tags) {
	for _, tag := range t {
		if strings.HasPrefix(aws.ToString(tag.Key), SharedTagPrefix) {
			shared = append(shared, tag)
		} else {
			other = append(other, tag)
		}
	}
	return shared, other
}

func (t EC2Tags) Report(ui packersdk.Ui) {
	for _, tag := range t {
		ui.Say(fmt.Sprintf("Adding tag: \"%s\": \"%s\"",
			aws.ToString(tag.Key), aws.ToString(tag.Value)))
	}
}

func (t TagMap) EC2Tags(ictx interpolate.Context, region string, state multistep.StateBag) (EC2Tags, error) {
	var ec2Tags []ec2types.Tag
	generatedData := packerbuilderdata.GeneratedData{State: state}
	ictx.Data = extractBuildInfo(region, state, &generatedData)

	for key, value := range t {
		interpolatedKey, err := interpolate.Render(key, &ictx)
		if err != nil {
			return nil, fmt.Errorf("Error processing tag: %s:%s - %s", key, value, err)
		}
		interpolatedValue, err := interpolate.Render(value, &ictx)
		if err != nil {
			return nil, fmt.Errorf("Error processing tag: %s:%s - %s", key, value, err)
		}
		ec2Tags = append(ec2Tags, ec2types.Tag{
			Key:   aws.String(interpolatedKey),
			Value: aws.String(interpolatedValue),
		})
	}
	return ec2Tags, nil
}

func (t TagMap) IamTags(ictx interpolate.Context, region string, state multistep.StateBag) ([]iamtypes.Tag, error) {
	var iamTags []iamtypes.Tag
	generatedData := packerbuilderdata.GeneratedData{State: state}
	ictx.Data = extractBuildInfo(region, state, &generatedData)

	for key, value := range t {
		interpolatedKey, err := interpolate.Render(key, &ictx)
		if err != nil {
			return nil, fmt.Errorf("Error processing tag: %s:%s - %s", key, value, err)
		}
		interpolatedValue, err := interpolate.Render(value, &ictx)
		if err != nil {
			return nil, fmt.Errorf("Error processing tag: %s:%s - %s", key, value, err)
		}
		iamTags = append(iamTags, iamtypes.Tag{
			Key:   aws.String(interpolatedKey),
			Value: aws.String(interpolatedValue),
		})
	}
	return iamTags, nil
}

func (t EC2Tags) TagSpecifications(resourceType ...ec2types.ResourceType) []ec2types.TagSpecification {
	var tagSpecs []ec2types.TagSpecification
	if len(t) > 0 {
		for _, resource := range resourceType {
			runTags := ec2types.TagSpecification{
				ResourceType: resource,
				Tags:         t,
			}
			tagSpecs = append(tagSpecs, runTags)
		}
	}
	return tagSpecs
}
