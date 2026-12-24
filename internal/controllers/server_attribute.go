package controllers

import (
	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
)

// FiberServerEvaluator evaluates the derived [core.FiberServer] [BeamAttribute],
// recording both the local server name under "FiberServer" (defaulting to "primary")
// and the namespaced server name "rays.fiber.<name>" under the parent "Server" attribute.
type FiberServerEvaluator struct {
	FiberServer
}

var (
	_, _                               = any(&FiberServerEvaluator{}).(DerivedBeamAttributeEvaluator)
	_    DerivedBeamAttributeEvaluator = &FiberServerEvaluator{}
)

// EvaluateBeamAttribute implements [BeamAttributeEvaluator].
func (this *FiberServerEvaluator) EvaluateBeamAttribute(beam Beam) (string, Error) {
	vals, err := DefaultTypeCache.ParseForInterface[FiberServer](beam.AnnotatedType())
	if err != nil {
		return "", err
	}
	name := vals.GetOrDefault("Name", defaultServerName)
	if name == "" {
		name = defaultServerName
	}
	return name, nil
}

// EvaluateParentBeamAttribute implements [DerivedBeamAttributeEvaluator].
func (this *FiberServerEvaluator) EvaluateParentBeamAttribute(beam Beam) (string, Error) {
	return FiberServerPrefix + "." + beam.Attributes()["FiberServer"], nil
}
