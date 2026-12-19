package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"mem/application/ports"
)

func TestInitialModel_PreparaFormularioYDespachaEventos(t *testing.T) {
	mems := manyMemories(2)
	m := initialModel(Config{
		MemoryRepo:      &fakeMemRepo{mems: mems},
		SettingsRepo:    tuiSettingsStub{data: &ports.SettingsData{}},
		MaintenanceRepo: fakeMaintenanceRepo{},
		Root:            t.TempDir(),
		Project:         "demo",
	})
	if len(m.memories) != 2 || m.saveType.Value() != "learning" || m.screen != screenList {
		t.Fatalf("modelo inicial incompleto: memorias=%d tipo=%q pantalla=%d", len(m.memories), m.saveType.Value(), m.screen)
	}
	if m.Init() == nil {
		t.Fatal("Init debe programar el cursor")
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(model)
	if !m.ready || m.width != 100 || m.height != 30 {
		t.Fatalf("tamaño de terminal ignorado: %+v", m)
	}
	_ = m.View()
	next, _ = m.Update(keyMsg("enter"))
	m = next.(model)
	if m.screen != screenDetail {
		t.Fatalf("enter no abrió detalle: %d", m.screen)
	}
	next, _ = m.Update(keyMsg("esc"))
	if next.(model).screen != screenList {
		t.Fatal("esc no volvió a lista")
	}
}

func TestScreenRegistry_CoversEveryScreen(t *testing.T) {
	all := []screen{
		screenList,
		screenDetail,
		screenSave,
		screenMaintenance,
		screenMaintenanceConfirm,
		screenConfig,
		screenImport,
		screenOptimize,
		screenOptimizeDetail,
		screenOptimizeConfirm,
		screenOptimizeAllConfirm,
		screenEditSetting,
		screenUsage,
		screenDocs,
		screenSocratica,
		screenSocraticaDetail,
		screenSocraticaQuestions,
		screenSpecification,
	}
	for _, s := range all {
		if _, ok := screenRegistry[s]; !ok {
			t.Fatalf("pantalla %d sin registrar en screenRegistry", s)
		}
	}
}

// TestConfigOctopusToggle_SetsStatusTimer verifica C-004: alternar Octopus AAR
// muestra el aviso de confirmación fijando statusTimer > 0.
func TestConfigOctopusToggle_SetsStatusTimer(t *testing.T) {
	m := initialModel(Config{
		MemoryRepo:      &fakeMemRepo{},
		SettingsRepo:    tuiSettingsStub{data: &ports.SettingsData{}},
		MaintenanceRepo: fakeMaintenanceRepo{},
		Root:            t.TempDir(),
		Project:         "demo",
	})
	m.screen = screenConfig
	m.configCursor = configRowOctopus
	m.statusTimer = 0
	m.statusMsg = ""

	next, _ := m.Update(keyMsg("enter"))
	got := next.(model)
	if got.statusTimer <= 0 || got.statusMsg == "" {
		t.Fatalf("toggle Octopus no activó statusTimer: timer=%d msg=%q", got.statusTimer, got.statusMsg)
	}
}
