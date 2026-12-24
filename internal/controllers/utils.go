package controllers

import (
	"fmt"
	"reflect"
	"slices"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"
	. "github.com/BeamFoundry/rays/pkg/util"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
)

// FiberServerPrefix is the parent Server attribute namespace prefix for Rays Fiber servers.
const FiberServerPrefix = "rays.fiber"

const defaultServerName = "primary"

func validateNoLegacyServerAnnotation(t reflect.Type, kind string) Error {
	if t == nil {
		return nil
	}
	if DefaultTypeCache.HasAnnotation[Server](t) {
		return NewError(
			"LegacyServerAttribute",
			fmt.Sprintf("%s %s uses deprecated Server annotation; use FiberServer instead", kind, t),
		)
	}
	return nil
}

// HasRequestMappingPath reports whether pathFilter embeds a [RequestMapping] with a non-empty Path tag.
func HasRequestMappingPath(pathFilter FiberPathFilter) bool {
	if pathFilter == nil {
		return false
	}
	field := DefaultTypeCache.FindFieldWithAnnotation[RequestMapping](reflect.TypeOf(pathFilter))
	if field == nil {
		return false
	}
	p, ok := field.Tag.Lookup("Path")
	return ok && p != ""
}

// HasMappedPathFilter reports whether any filter in filters has a non-empty [RequestMapping] Path.
func HasMappedPathFilter(filters []FiberPathFilter) bool {
	return slices.ContainsFunc(filters, HasRequestMappingPath)
}

func CopyPrivateToPublic(source, destination any) {
	st := reflect.TypeOf(source).Elem()
	dt := reflect.TypeOf(destination).Elem()
	for i := range st.NumField() {
		capitalized := CaseUtils(st.Field(i).Name).Capitalize().String()
		if dst, ok := dt.FieldByName(capitalized); ok {
			field := reflect.ValueOf(source).Elem().Field(i)
			if field.Kind() == reflect.Pointer {
				field = field.Elem()
			}
			if field.Type() != dst.Type {
				continue
			}
			value := UnprotectValue(field)
			reflect.ValueOf(destination).Elem().FieldByName(capitalized).Set(value)
		}
	}
}

func toAny[T any](s []T) []any {
	anySlice := make([]any, len(s))
	for i, v := range s {
		anySlice[i] = v
	}
	return anySlice
}
