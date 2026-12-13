package storegateway

import "fmt"

// DefinitionRestorer restores one definition family for a tenant/environment.
type DefinitionRestorer interface {
	RestoreDefs(tenant, env string) error
}

// RestoreDefsFunc adapts a host composition function to DefinitionRestorer.
type RestoreDefsFunc func(tenant, env string) error

// RestoreDefs implements DefinitionRestorer.
func (f RestoreDefsFunc) RestoreDefs(tenant, env string) error {
	if f == nil {
		return fmt.Errorf("ERR_RELOAD_UNSUPPORTED: nil RestoreDefsFunc")
	}
	return f(tenant, env)
}

// CombinedRestorer restores schemas before workflows. Workflow validation may
// query schema metadata, so reversing the order can reject valid definitions.
type CombinedRestorer struct {
	Schemas   DefinitionRestorer
	Workflows DefinitionRestorer
}

// NewCombinedRestorer creates the standard schema-then-workflow restorer.
func NewCombinedRestorer(schemas, workflows DefinitionRestorer) *CombinedRestorer {
	return &CombinedRestorer{Schemas: schemas, Workflows: workflows}
}

// RestoreDefs implements ReloadConfig.Restorer.
func (r *CombinedRestorer) RestoreDefs(tenant, env string) error {
	if r == nil || r.Schemas == nil {
		return fmt.Errorf("ERR_RELOAD_UNSUPPORTED: combined restorer 缺少 Schemas")
	}
	if err := r.Schemas.RestoreDefs(tenant, env); err != nil {
		return fmt.Errorf("restore schemas: %w", err)
	}
	if r.Workflows != nil {
		if err := r.Workflows.RestoreDefs(tenant, env); err != nil {
			return fmt.Errorf("restore workflows: %w", err)
		}
	}
	return nil
}
