//go:build !linux

package card

import "fmt"

func openResource(resource string) (*Card, error) {
	return nil, fmt.Errorf("direct PCIe BAR0 access is supported on Linux only")
}
