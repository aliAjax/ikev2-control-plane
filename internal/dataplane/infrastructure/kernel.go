package infrastructure

import (
	"context"
	"fmt"
)

type KernelInstaller struct{}

func (KernelInstaller) Install(context.Context, uint32, uint32) error {
	return fmt.Errorf("kernel IPsec installer not enabled")
}
func (KernelInstaller) Remove(context.Context, uint32) error {
	return fmt.Errorf("kernel IPsec installer not enabled")
}
