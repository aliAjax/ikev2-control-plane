package infrastructure

import (
	"context"
	"fmt"

	dataplaneapp "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/application"
)

type KernelInstaller struct{ enabled bool }

func NewKernelInstaller(enabled bool) dataplaneapp.Installer {
	if enabled {
		return &KernelInstaller{enabled: true}
	}
	var k *KernelInstaller
	return k
}

func (k *KernelInstaller) Install(context.Context, uint32, uint32) error {
	if k == nil || !k.enabled {
		return fmt.Errorf("kernel IPsec installer not enabled")
	}
	return nil
}

func (k *KernelInstaller) Remove(context.Context, uint32) error {
	if k == nil || !k.enabled {
		return fmt.Errorf("kernel IPsec installer not enabled")
	}
	return nil
}
