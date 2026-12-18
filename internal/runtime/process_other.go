//go:build !unix

package runtime

import "os/exec"

func configureProcessGroup(*exec.Cmd) {}

func stopProcessGroup(*exec.Cmd) error { return nil }
