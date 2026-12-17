// Package modding has header loading and handling for guest modules, dependency resolution and host binding instantiation utilities.
package modding

import (
	"context"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero"
)

/*
HostModuleBuilder registers functions inside the runtime.

When a GuestInstance calls a host function, the go function is called.

There's not really a need to make more than one Runtime.
*/
type HostModuleBuilder struct {
	rt     wazero.Runtime
	module wazero.HostModuleBuilder
	name   string
}

type HostBinding = struct {
	Module string
	Name   string
	Method any
}

// InstantiateHostModules instantiates new host modules and registers each binding to the correct one.
func InstantiateHostModules(ctx context.Context, rt wazero.Runtime, bindings []HostBinding) error {
	modules := make(map[string]wazero.HostModuleBuilder)

	for i := range bindings {
		b := bindings[i]
		m, exists := modules[b.Module]
		if !exists {
			m = rt.NewHostModuleBuilder(b.Module)
			modules[b.Module] = m
		}
		m.NewFunctionBuilder().WithFunc(b.Method).Export(b.Name)
	}

	err_list := []error{}
	for name, m := range modules {
		comp, err := m.Compile(ctx)
		if err != nil {
			err_list = append(err_list, fmt.Errorf("failed to compile host module %q: %w", name, err))
			continue
		}
		defer comp.Close(ctx)
		mod, err := rt.InstantiateModule(ctx, comp, wazero.NewModuleConfig())
		if err != nil {
			err_list = append(err_list, fmt.Errorf("failed to instantiate host module %q: %w", name, err))
			continue
		}
		_ = mod
	}
	return errors.Join(err_list...)
}
