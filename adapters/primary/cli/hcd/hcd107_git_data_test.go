package hcd

import (
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

func TestHCD107GitPolicy_ResponseIncludesPassiveGitData(t *testing.T) {
	v := usecases.HCDView{
		Unit: domain.Unit{ID: "HCD-107", Kind: domain.KindEvolution, Lane: domain.LaneFast, State: domain.UnitActive},
		Git: &usecases.HCDGitInfo{
			Flow:      domain.HCDGitFlowOff,
			Repo:      true,
			Branch:    "main",
			Protected: true,
			Dirty:     false,
		},
	}
	resp := toResponse(v, nil, nil)
	raw, ok := resp.Data["git"]
	if !ok {
		t.Fatalf("expected data.git in response: %+v", resp.Data)
	}
	info, ok := raw.(*usecases.HCDGitInfo)
	if !ok || info.Flow != domain.HCDGitFlowOff || info.Branch != "main" || !info.Protected {
		t.Fatalf("unexpected data.git: %#v", raw)
	}
}
