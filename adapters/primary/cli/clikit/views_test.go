package clikit

import (
	"errors"
	"testing"

	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

func TestDepsViews_ProjectCapabilitiesAndNilSafe(t *testing.T) {
	var nilDeps *Deps
	if got := nilDeps.Core(); got.Root != "" || got.Project != "" {
		t.Fatalf("nil.Core() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.Hooks(); got.Root != "" {
		t.Fatalf("nil.Hooks() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.Review(); got.Root != "" {
		t.Fatalf("nil.Review() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.Compression(); got.CompressionAdaptiveThreshold != 0 {
		t.Fatalf("nil.Compression() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.Expand(); got.InstinctGlobalErr != nil {
		t.Fatalf("nil.Expand() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.SocraticaView(); got.Flow != nil {
		t.Fatalf("nil.SocraticaView() = %+v, esperaba valor cero", got)
	}
	if got := nilDeps.HCDView(); got.HCD != nil {
		t.Fatalf("nil.HCDView() = %+v, esperaba valor cero", got)
	}

	hcd := &usecases.HCD{}
	socratica := &usecases.SocraticaFlow{}
	instincts := &usecases.Instincts{}
	globalErr := errors.New("boom")

	maxLevel := ports.CompressionLevelFromSetting(domain.CompressionLevelMax)
	d := &Deps{
		Root:                         "/tmp/proj",
		Project:                      "proj-key",
		CompressionLevel:             maxLevel,
		CompressionAdaptiveThreshold: 0.75,
		Instincts:                    instincts,
		InstinctGlobalErr:            globalErr,
		HCD:                          hcd,
		Socratica:                    socratica,
	}

	if c := d.Core(); c.Root != "/tmp/proj" || c.Project != "proj-key" {
		t.Fatalf("Core() perdió identidad: %+v", c)
	}
	if h := d.Hooks(); h.Root != "/tmp/proj" || h.Project != "proj-key" {
		t.Fatalf("Hooks() perdió identidad: %+v", h)
	}
	if r := d.Review(); r.Root != "/tmp/proj" || r.Project != "proj-key" {
		t.Fatalf("Review() perdió identidad: %+v", r)
	}
	if cmp := d.Compression(); cmp.CompressionLevel != maxLevel || cmp.CompressionAdaptiveThreshold != 0.75 {
		t.Fatalf("Compression() perdió configuración: %+v", cmp)
	}
	if exp := d.Expand(); exp.Instincts != instincts || !errors.Is(exp.InstinctGlobalErr, globalErr) {
		t.Fatalf("Expand() perdió dependencias: %+v", exp)
	}
	if soc := d.SocraticaView(); soc.Flow != socratica || soc.Project != "proj-key" {
		t.Fatalf("SocraticaView() perdió dependencias: %+v", soc)
	}
	if hv := d.HCDView(); hv.HCD != hcd || hv.Root != "/tmp/proj" {
		t.Fatalf("HCDView() perdió dependencias: %+v", hv)
	}
}
