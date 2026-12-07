// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

//go:generate packer-sdc struct-markdown
//go:generate packer-sdc mapstructure-to-hcl2 -type BlockDevice

package common

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"
)

const (
	minIops       = 100
	maxIopsIo1    = 64000
	maxIopsIo2    = 256000
	minIopsGp3    = 3000
	maxIopsGp3    = 80000
	minThroughput = 125
	maxThroughput = 2000

	minVolumeInitializationRate = 100
	maxVolumeInitializationRate = 300
)

// These will be attached when launching your instance. Your
// options here may vary depending on the type of VM you use.
//
// Example use case:
//
// The following mapping will tell Packer to encrypt the root volume of the
// build instance at launch using a specific non-default kms key:
//
// HCL2 example:
//
// ```hcl
//
//	launch_block_device_mappings {
//	    device_name = "/dev/sda1"
//	    encrypted = true
//	    kms_key_id = "1a2b3c4d-5e6f-1a2b-3c4d-5e6f1a2b3c4d"
//	}
//
// ```
//
// JSON example:
// ```json
// "launch_block_device_mappings": [
//
//	{
//	   "device_name": "/dev/sda1",
//	   "encrypted": true,
//	   "kms_key_id": "1a2b3c4d-5e6f-1a2b-3c4d-5e6f1a2b3c4d"
//	}
//
// ]
// ```
//
// Please note that the kms_key_id option in this example exists for
// launch_block_device_mappings but not ami_block_device_mappings.
//
// Documentation for Block Devices Mappings can be found here:
// https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/block-device-mapping-concepts.html
type BlockDevice struct {
	// Indicates whether the EBS volume is deleted on instance termination.
	// Default false. NOTE: If this value is not explicitly set to true and
	// volumes are not cleaned up by an alternative method, additional volumes
	// will accumulate after every build.
	DeleteOnTermination bool `mapstructure:"delete_on_termination" required:"false"`
	// The device name exposed to the instance (for example, /dev/sdh or xvdh).
	// Required for every device in the block device mapping.
	DeviceName string `mapstructure:"device_name" required:"false"`
	// Indicates whether or not to encrypt the volume. By default, Packer will
	// keep the encryption setting to what it was in the source image. Setting
	// false will result in an unencrypted device, and true will result in an
	// encrypted one.
	Encrypted config.Trilean `mapstructure:"encrypted" required:"false"`
	// The number of I/O operations per second (IOPS) that the volume supports.
	// For gp3 volumes, valid values are 3,000 to 80,000.
	// For io1 volumes, valid values are 100 to 64,000. For io2 volumes,
	// valid values are 100 to 256,000, with an IOPS-to-GiB ratio up to 1,000:1.
	// Achieving 256,000 IOPS requires a Nitro-based instance.
	// See the documentation on
	// [IOPs](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_EbsBlockDevice.html)
	// for more information
	IOPS *int32 `mapstructure:"iops" required:"false"`
	// Suppresses the specified device included in the block device mapping of
	// the AMI.
	NoDevice bool `mapstructure:"no_device" required:"false"`
	// The ID of the snapshot.
	SnapshotId string `mapstructure:"snapshot_id" required:"false"`
	// The throughput for gp3 volumes, only valid for gp3 types.
	// Valid values are 125 to 2,000 MiB/s.
	// See the documentation on
	// [Throughput](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_EbsBlockDevice.html)
	// for more information
	Throughput *int32 `mapstructure:"throughput" required:"false"`
	// Specifies the Amazon EBS Provisioned Rate for Volume Initialization, in
	// MiB/s (valid range: 100 to 300), for snapshot-backed EBS volumes when
	// launching the build instance. Ignored for non-snapshot volumes and never
	// carried into the resulting AMI.
	VolumeInitializationRate *int32 `mapstructure:"volume_initialization_rate" required:"false"`
	// The virtual device name. See the documentation on
	// [Block Device Mapping](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/block-device-mapping-concepts.html)
	// for more information.
	//
	// Note: virtual_name only applies for ephemeral (instance) volumes. Any
	// EBS-backed volume will have a `snapshot_id` instead.
	//
	// The volume virtual_name should be in the `ephemeral[0-23]` form, e.g. ephemeral1
	VirtualName string `mapstructure:"virtual_name" required:"false"`
	// The volume type. gp2 & gp3 for General Purpose (SSD) volumes, io1 & io2
	// for Provisioned IOPS (SSD) volumes, st1 for Throughput Optimized HDD,
	// sc1 for Cold HDD, and standard for Magnetic volumes.
	VolumeType string `mapstructure:"volume_type" required:"false"`
	// The size of the volume, in GiB. Required if not specifying a
	// snapshot_id.
	VolumeSize int32 `mapstructure:"volume_size" required:"false"`
	// ID, alias or ARN of the KMS key to use for boot volume encryption.
	// This option exists for launch_block_device_mappings but not
	// ami_block_device_mappings. The kms key id defined here only applies to
	// the original build region; if the AMI gets copied to other regions, the
	// volume in those regions will be encrypted by the default EBS KMS key.
	// For valid formats see KmsKeyId in the [AWS API docs -
	// CopyImage](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_CopyImage.html)
	// This field is validated by Packer. When using an alias, you will have to
	// prefix kms_key_id with alias/.
	KmsKeyId string `mapstructure:"kms_key_id" required:"false"`
}

type BlockDevices []BlockDevice

func (bds BlockDevices) BuildEC2BlockDeviceMappings() []ec2types.BlockDeviceMapping {
	var blockDevices []ec2types.BlockDeviceMapping

	for _, blockDevice := range bds {
		blockDevices = append(blockDevices, blockDevice.BuildEC2BlockDeviceMapping())
	}
	return blockDevices
}

func (blockDevice BlockDevice) BuildEC2BlockDeviceMapping() ec2types.BlockDeviceMapping {

	mapping := ec2types.BlockDeviceMapping{
		DeviceName: aws.String(blockDevice.DeviceName),
	}

	if blockDevice.NoDevice {
		mapping.NoDevice = aws.String("")
		return mapping
	} else if blockDevice.VirtualName != "" {
		if strings.HasPrefix(blockDevice.VirtualName, "ephemeral") {
			mapping.VirtualName = aws.String(blockDevice.VirtualName)
		}
		return mapping
	}

	ebsBlockDevice := &ec2types.EbsBlockDevice{
		DeleteOnTermination: aws.Bool(blockDevice.DeleteOnTermination),
	}

	if blockDevice.VolumeType != "" {
		ebsBlockDevice.VolumeType = ec2types.VolumeType(blockDevice.VolumeType)
	}

	if blockDevice.VolumeSize > 0 {
		ebsBlockDevice.VolumeSize = &blockDevice.VolumeSize
	}

	switch blockDevice.VolumeType {
	case "io1", "io2", "gp3":
		ebsBlockDevice.Iops = blockDevice.IOPS
	}

	// Throughput is only valid for gp3 types
	if blockDevice.VolumeType == "gp3" {
		ebsBlockDevice.Throughput = blockDevice.Throughput
	}

	if blockDevice.VolumeInitializationRate != nil {
		ebsBlockDevice.VolumeInitializationRate = blockDevice.VolumeInitializationRate
	}

	// You cannot specify Encrypted if you specify a Snapshot ID
	if blockDevice.SnapshotId != "" {
		ebsBlockDevice.SnapshotId = aws.String(blockDevice.SnapshotId)
	}
	ebsBlockDevice.Encrypted = blockDevice.Encrypted.ToBoolPointer()

	if blockDevice.KmsKeyId != "" {
		ebsBlockDevice.KmsKeyId = aws.String(blockDevice.KmsKeyId)
	}

	mapping.Ebs = ebsBlockDevice

	return mapping
}

var iopsRatios = map[string]int32{
	"io1": 50,
	"io2": 1000,
}

func (b *BlockDevice) Prepare(ctx *interpolate.Context) error {
	if b.DeviceName == "" {
		return fmt.Errorf("The `device_name` must be specified " +
			"for every device in the block device mapping.")
	}

	// Warn that encrypted must be true or nil when setting kms_key_id
	if b.KmsKeyId != "" && b.Encrypted.False() {
		return fmt.Errorf("The device %v, must also have `encrypted: "+
			"true` when setting a kms_key_id.", b.DeviceName)
	}

	if ratio, ok := iopsRatios[b.VolumeType]; b.VolumeSize != 0 && ok {
		if b.IOPS != nil && (*b.IOPS/b.VolumeSize > ratio) {
			return fmt.Errorf("%s: the maximum ratio of provisioned IOPS to requested volume size "+
				"(in GiB) is %v:1 for %s volumes", b.DeviceName, ratio, b.VolumeType)
		}

		var maxIops int32 = maxIopsIo1
		if b.VolumeType == "io2" {
			maxIops = maxIopsIo2
		}
		if b.IOPS != nil && (*b.IOPS < minIops || *b.IOPS > maxIops) {
			return fmt.Errorf("IOPS must be between %d and %d for device %s",
				minIops, maxIops, b.DeviceName)
		}
	}

	if b.VolumeType == "gp3" {
		if b.Throughput != nil && (*b.Throughput < minThroughput || *b.Throughput > maxThroughput) {
			return fmt.Errorf("Throughput must be between %d and %d for device %s",
				minThroughput, maxThroughput, b.DeviceName)
		}

		if b.IOPS != nil && (*b.IOPS < minIopsGp3 || *b.IOPS > maxIopsGp3) {
			return fmt.Errorf("IOPS must be between %d and %d for device %s",
				minIopsGp3, maxIopsGp3, b.DeviceName)
		}
	} else if b.Throughput != nil {
		return fmt.Errorf("Throughput is only valid for gp3 volumes, %q is of type %s",
			b.DeviceName, b.VolumeType)
	}

	if b.VolumeInitializationRate != nil && !b.NoDevice && b.VirtualName == "" &&
		(*b.VolumeInitializationRate < minVolumeInitializationRate || *b.VolumeInitializationRate > maxVolumeInitializationRate) {
		return fmt.Errorf("VolumeInitializationRate must be between %d and %d for device %s",
			minVolumeInitializationRate, maxVolumeInitializationRate, b.DeviceName)
	}

	_, err := interpolate.RenderInterface(&b, ctx)
	return err
}

func filterVolumeInitializationRateForImage(mappings []ec2types.BlockDeviceMapping, sourceImage *ec2types.Image) {
	if sourceImage == nil || len(sourceImage.BlockDeviceMappings) == 0 {
		return
	}

	snapshotDevices := make(map[string]bool, len(sourceImage.BlockDeviceMappings))
	for _, bdm := range sourceImage.BlockDeviceMappings {
		if bdm.DeviceName != nil && bdm.Ebs != nil && bdm.Ebs.SnapshotId != nil && *bdm.Ebs.SnapshotId != "" {
			snapshotDevices[*bdm.DeviceName] = true
		}
	}

	for i := range mappings {
		ebs := mappings[i].Ebs
		if ebs == nil || ebs.VolumeInitializationRate == nil {
			continue
		}
		hasSnapshot := ebs.SnapshotId != nil && *ebs.SnapshotId != ""
		inheritsSnapshot := mappings[i].DeviceName != nil && snapshotDevices[*mappings[i].DeviceName]
		if !hasSnapshot && !inheritsSnapshot {
			ebs.VolumeInitializationRate = nil
		}
	}
}

func (bds BlockDevices) Prepare(ctx *interpolate.Context) (errs []error) {
	for _, block := range bds {
		if err := block.Prepare(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
