//go:build !linux

package main

type instanceGuard struct{}

func acquireSingleInstance(_ bool) (*instanceGuard, bool, error) {
	return &instanceGuard{}, true, nil
}

func (g *instanceGuard) Release() {}
