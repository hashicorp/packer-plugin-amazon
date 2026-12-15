// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/packer-plugin-amazon/common/clients"

	"github.com/aws/aws-sdk-go-v2/service/ec2instanceconnect"

	"github.com/aws/aws-sdk-go-v2/service/ssm"
	pssm "github.com/hashicorp/packer-plugin-amazon/common/ssm"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/communicator/sshkey"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/net"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

type StepCreateSSMTunnel struct {
	AwsConfig        aws.Config
	Region           string
	LocalPortNumber  int
	RemotePortNumber int
	SSMAgentEnabled  bool
	SSHConfig        *communicator.SSH
	PauseBeforeSSM   time.Duration
	DocumentName     string
	// ReconnectOnReboot restarts the session when the instance's SSM agent disconnects.
	ReconnectOnReboot bool
	stopSSMCommand    func()
}

// Run executes the Packer build step that creates a session tunnel.
func (s *StepCreateSSMTunnel) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packersdk.Ui)

	if !s.SSMAgentEnabled {
		return multistep.ActionContinue
	}

	// Wait for the remote port to become available
	if s.PauseBeforeSSM > 0 {
		ui.Say(fmt.Sprintf("Waiting %s before establishing the SSM session...", s.PauseBeforeSSM))
		select {
		case <-time.After(s.PauseBeforeSSM):
			break
		case <-ctx.Done():
			return multistep.ActionHalt
		}
	}

	// Configure local port number
	if err := s.ConfigureLocalHostPort(ctx); err != nil {
		err := fmt.Errorf("error finding an available port to initiate a session tunnel: %s", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	// Get instance information
	instance, ok := state.Get("instance").(ec2types.Instance)
	if !ok {
		err := fmt.Errorf("error encountered in obtaining target instance id for session tunnel")
		ui.Error(err.Error())
		state.Put("error", err)
		return multistep.ActionHalt
	}

	state.Put("sessionPort", s.LocalPortNumber)

	ssmCtx, ssmCancel := context.WithCancel(ctx)
	s.stopSSMCommand = ssmCancel
	ec2Client := state.Get("ec2v2").(clients.Ec2Client)

	ssmconn := ssm.NewFromConfig(s.AwsConfig)
	ssmEndpoint, err := resolveSSMEndpoint(ctx, ssmconn)
	if err != nil {
		// session-manager-plugin falls back to its default endpoint when none is given.
		log.Printf("[WARN] ssm: unable to resolve SSM endpoint, session-manager-plugin will use its default: %s", err)
	}
	session := pssm.Session{
		SvcClient:                ssmconn,
		InstanceID:               aws.ToString(instance.InstanceId),
		RemotePort:               s.RemotePortNumber,
		LocalPort:                s.LocalPortNumber,
		Region:                   s.Region,
		Endpoint:                 ssmEndpoint,
		Ec2Client:                ec2Client,
		DocumentName:             s.DocumentName,
		RestartOnAgentDisconnect: s.ReconnectOnReboot,
	}
	go s.CreatePersistentSSMSession(ssmCtx, ui, &session, instance)

	return multistep.ActionContinue
}

func (s *StepCreateSSMTunnel) CreatePersistentSSMSession(ctx context.Context, ui packersdk.Ui, session *pssm.Session,
	instance ec2types.Instance) {
	sessionChan := make(chan struct{})

	go func() {
		// SSH public key sent expires every minute.
		// Send it upon each reconnect to ensure it is always valid.
		for range sessionChan {
			if len(s.SSHConfig.SSHPrivateKey) != 0 && s.SSHConfig.SSHKeyPairName == "" {
				ui.Say("Uploading SSH public key to instance")
				err := s.sendUserSSHPublicKey(ctx, instance, s.SSHConfig.SSHPrivateKey)
				if err != nil {
					ui.Error(err.Error())
				}
			}
		}
	}()

	err := session.Start(ctx, ui, sessionChan)
	if err != nil {
		ui.Error(fmt.Sprintf("ssm error: %s", err))
	}
}

func (s *StepCreateSSMTunnel) sendUserSSHPublicKey(
	ctx context.Context,
	instance ec2types.Instance,
	privateKey []byte,
) error {
	publicKey, err := sshkey.PublicKeyFromPrivate(privateKey)
	if err != nil {
		return fmt.Errorf("Error getting public key from private key: %s", err)
	}
	svc := ec2instanceconnect.NewFromConfig(s.AwsConfig)
	input := &ec2instanceconnect.SendSSHPublicKeyInput{
		AvailabilityZone: aws.String(*instance.Placement.AvailabilityZone),
		InstanceId:       aws.String(*instance.InstanceId),
		InstanceOSUser:   aws.String(s.SSHConfig.SSHUsername),
		SSHPublicKey:     aws.String(strings.TrimSuffix(string(publicKey), "\n")),
	}
	log.Printf("Sending public key to instance: %s", *input.InstanceId)
	result, err := svc.SendSSHPublicKey(ctx, input)
	if err != nil {
		err := fmt.Errorf(`
        error encountered in sending public key to instance: %s
      Check the key type and length are valid in AWS API.
      https://docs.aws.amazon.com/ec2-instance-connect/latest/APIReference/API_SendSSHPublicKey.html`, err)
		return err
	} else {
		if result.Success {
			return nil
		}
	}
	return fmt.Errorf("Failed to send public key to instance")
}

// Cleanup terminates an active session on AWS, which in turn terminates the associated tunnel process running on the local machine.
func (s *StepCreateSSMTunnel) Cleanup(state multistep.StateBag) {
	if !s.SSMAgentEnabled {
		return
	}

	if s.stopSSMCommand != nil {
		s.stopSSMCommand()
	}
}

// ConfigureLocalHostPort finds an available port on the localhost that can be used for the remote tunnel.
// Defaults to using s.LocalPortNumber if it is set.
func (s *StepCreateSSMTunnel) ConfigureLocalHostPort(ctx context.Context) error {
	minPortNumber, maxPortNumber := 8000, 9000

	if s.LocalPortNumber != 0 {
		minPortNumber = s.LocalPortNumber
		maxPortNumber = minPortNumber
	}

	// Find an available TCP port for our HTTP server
	l, err := net.ListenRangeConfig{
		Min:     minPortNumber,
		Max:     maxPortNumber,
		Addr:    "0.0.0.0",
		Network: "tcp",
	}.Listen(ctx)
	if err != nil {
		return err
	}

	s.LocalPortNumber = l.Port
	// Stop listening on selected port so that the AWS session-manager-plugin can use it.
	// The port is closed right before we start the session to avoid two Packer builds from getting the same port - fingers-crossed
	l.Close()

	return nil

}

// resolveSSMEndpoint returns the SSM API endpoint that client sends requests to,
// e.g. https://ssm.us-east-1.amazonaws.com, honouring any custom endpoint,
// FIPS or dual-stack configuration.
func resolveSSMEndpoint(ctx context.Context, client *ssm.Client) (string, error) {
	o := client.Options()
	params := ssm.EndpointParameters{
		UseDualStack: aws.Bool(o.EndpointOptions.UseDualStackEndpoint == aws.DualStackEndpointStateEnabled),
		UseFIPS:      aws.Bool(o.EndpointOptions.UseFIPSEndpoint == aws.FIPSEndpointStateEnabled),
		Endpoint:     o.BaseEndpoint,
	}
	if o.Region != "" {
		params.Region = aws.String(o.Region)
	}
	endpoint, err := o.EndpointResolverV2.ResolveEndpoint(ctx, params)
	if err != nil {
		return "", err
	}
	return endpoint.URI.String(), nil
}
