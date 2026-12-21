//go:build !unix

package seshcli

import "os/exec"

func detach(*exec.Cmd) {}
