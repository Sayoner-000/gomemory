package console

import (
	"os"
	"strings"
	"testing"

	"mem/assets"
)

func TestPortableInstallersUseCurrentTerminalMark(t *testing.T) {
	for _, file := range []string{"../../../scripts/install.sh"} {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, mark := range []string{assets.MascotDark256, assets.MascotLight256} {
			if !strings.Contains(string(content), strings.TrimSuffix(mark, "\n")) {
				t.Errorf("%s conserva una marca diferente", file)
			}
		}
	}
}
