package hcd

import "testing"

// HCD-099 (F): la skill hcd pide --client <agente> y en agy el agente se
// llama agy; antes el motor respondía «cliente inválido: agy».
func TestHCD099ClientAgy(t *testing.T) {
	p, err := parse([]string{"show", "--json", "--client", "agy"})
	if err != nil {
		t.Fatalf("--client agy rechazado: %v", err)
	}
	if p.client != "agy" {
		t.Fatalf("client = %q, quiero agy", p.client)
	}
}
