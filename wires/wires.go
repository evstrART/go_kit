package wires

import "fmt"

func ErrNotProvided(flag string) error {
	return fmt.Errorf("--%s is not provided", flag)
}
