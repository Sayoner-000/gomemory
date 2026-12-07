package cli

import (
	"context"
	"errors"
	"math/rand"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/application/ports"
)

type storeDoctor struct {
	bytes    int64
	probeErr error
}

func (s storeDoctor) Put(context.Context, string, string, string, string) (string, error) {
	return "", nil
}
func (s storeDoctor) Get(context.Context, string) (string, ports.OriginalMeta, bool, error) {
	return "", ports.OriginalMeta{}, false, nil
}
func (s storeDoctor) Purge(context.Context) (int, int64, error) {
	return 0, 0, errors.New("el doctor no debe purgar")
}
func (s storeDoctor) Usage(context.Context) (int64, int, error) { return s.bytes, 3, nil }
func (s storeDoctor) CheckWritable(context.Context) error       { return s.probeErr }

type doctorClock struct{ now time.Time }

func (c *doctorClock) Now() time.Time { return c.now }

// HCD-086: el diagnóstico no borra originales caducados ni expulsa los que
// superan el tope.
func TestDoctorCompression_NoBorraOriginales(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clk := &doctorClock{now: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)}
	amplio := persistence.NewOriginalStoreRepository(db, clk, 7, 0)
	rng := rand.New(rand.NewSource(1))
	for range 4 { // incompresible: 4 × 300 KB superan un tope de 1 MB
		b := make([]byte, 300<<10)
		rng.Read(b)
		if _, err := amplio.Put(ctx, "p", string(b), "prose", "prose"); err != nil {
			t.Fatal(err)
		}
	}
	clk.now = clk.now.Add(30 * 24 * time.Hour) // todos caducados
	if _, n, _ := amplio.Usage(ctx); n != 4 {
		t.Fatalf("preparación: %d refs, se esperaban 4", n)
	}

	for _, store := range []ports.OriginalStoreRepository{amplio, persistence.NewOriginalStoreRepository(db, clk, 7, 1)} {
		deps := &Deps{SettingsRepo: &memSettingsRepo{s: ports.SettingsData{ContextCompressionLevel: "max"}}, OriginalStore: store}
		c := buildDoctorCompression(deps, root)
		if !c.StoreWritable {
			t.Errorf("el almacén escribible debe constar como escribible: %+v", c)
		}
		if _, n, _ := amplio.Usage(ctx); n != 4 {
			t.Fatalf("el diagnóstico borró originales: quedan %d de 4", n)
		}
	}
}

// T072 — sección Compresión de mem doctor.
func TestDoctorCompression(t *testing.T) {
	root := t.TempDir()
	deps := &Deps{SettingsRepo: &memSettingsRepo{s: ports.SettingsData{ContextCompressionLevel: "max", CompressionOriginalsMaxMB: 10}}, OriginalStore: storeDoctor{bytes: 1 << 19}}
	c := buildDoctorCompression(deps, root)
	if c.Level != "max" || c.Origin != "ajuste" || !c.StoreWritable || len(c.Problems) != 0 || c.OriginalsRefs != 3 {
		t.Errorf("estado sano inesperado: %+v", c)
	}
	deps.OriginalStore = storeDoctor{bytes: 1 << 19, probeErr: errors.New("readonly")}
	if c := buildDoctorCompression(deps, root); c.StoreWritable || len(c.Problems) != 1 {
		t.Errorf("max con almacén no escribible debe contar como problema (--strict): %+v", c)
	}
	deps.OriginalStore = storeDoctor{bytes: 9500 << 10} // 92,8 % de 10 MB
	if c := buildDoctorCompression(deps, root); !c.NearLimit || len(c.Problems) != 1 {
		t.Errorf("al 90 %% debe avisar: %+v", c)
	}
	deps.SettingsRepo = &memSettingsRepo{s: ports.SettingsData{ContextCompressionDisabled: true}}
	deps.OriginalStore = storeDoctor{probeErr: errors.New("x")}
	if c := buildDoctorCompression(deps, root); c.Level != "none" || len(c.Problems) != 0 || c.ToolOutput["claude"] != "inactivo" {
		t.Errorf("none con almacén caído no es un problema: %+v", c)
	}
}
