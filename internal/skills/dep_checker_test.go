package skills

import (
	"strings"
	"testing"
)

func TestImportToPipName(t *testing.T) {
	cases := []struct {
		importName string
		want       string
	}{
		{"cv2", "opencv-python"},
		{"PIL", "Pillow"},
		{"yaml", "pyyaml"},
		{"sklearn", "scikit-learn"},
		{"bs4", "beautifulsoup4"},
		{"dateutil", "python-dateutil"},
		{"dotenv", "python-dotenv"},
		{"pptx", "python-pptx"},
		{"docx", "python-docx"},
		{"attr", "attrs"},
		{"gi", "PyGObject"},
		{"psycopg2", "psycopg2-binary"},
		{"psycopg", "psycopg[binary]"},
		{"MySQLdb", "mysqlclient"},
		{"Crypto", "pycryptodome"},
		{"serial", "pyserial"},
		{"skimage", "scikit-image"},
		{"Levenshtein", "python-Levenshtein"},
		{"requests", "requests"},
		{"numpy", "numpy"},
		{"", ""},
	}
	for _, tc := range cases {
		t.Run(tc.importName, func(t *testing.T) {
			if got := importToPipName(tc.importName); got != tc.want {
				t.Errorf("importToPipName(%q) = %q, want %q", tc.importName, got, tc.want)
			}
		})
	}
}

func TestPipToImportName(t *testing.T) {
	cases := []struct {
		pipName string
		want    string
	}{
		{"opencv-python", "cv2"},
		{"Pillow", "PIL"},
		{"pyyaml", "yaml"},
		{"scikit-learn", "sklearn"},
		{"beautifulsoup4", "bs4"},
		{"psycopg2-binary", "psycopg2"},
		{"pycryptodome", "Crypto"},
		// Pass-through names have no differing import name.
		{"requests", ""},
		{"numpy", ""},
		{"", ""},
		{"totally-unknown-pkg", ""},
	}
	for _, tc := range cases {
		t.Run(tc.pipName, func(t *testing.T) {
			if got := pipToImportName(tc.pipName); got != tc.want {
				t.Errorf("pipToImportName(%q) = %q, want %q", tc.pipName, got, tc.want)
			}
		})
	}
}

// TestPipImportNamePairsInverse pins pipToImportName as the exact inverse of
// importToPipName over the shared table so the two maps can never drift apart.
func TestPipImportNamePairsInverse(t *testing.T) {
	for importName, pipName := range pipImportNamePairs {
		if importToPipName(importName) != pipName {
			t.Errorf("importToPipName(%q) != %q", importName, pipName)
		}
		if got := pipToImportName(pipName); got != importName {
			t.Errorf("pipToImportName(%q) = %q, want %q", pipName, got, importName)
		}
	}
}

func TestBuildImportCheckScript(t *testing.T) {
	t.Run("plain name", func(t *testing.T) {
		want := "try:\n import requests\nexcept ImportError:\n print(\"requests\")\n"
		if got := buildImportCheckScript([]string{"requests"}); got != want {
			t.Errorf("buildImportCheckScript(requests) =\n%q\nwant\n%q", got, want)
		}
	})
	t.Run("pip name with differing import name falls back", func(t *testing.T) {
		want := "try:\n import Pillow\nexcept ImportError:\n try:\n  import PIL\n except ImportError:\n  print(\"Pillow\")\n"
		if got := buildImportCheckScript([]string{"Pillow"}); got != want {
			t.Errorf("buildImportCheckScript(Pillow) =\n%q\nwant\n%q", got, want)
		}
	})
	t.Run("mixed names concatenated", func(t *testing.T) {
		got := buildImportCheckScript([]string{"pytesseract", "Pillow"})
		if !strings.Contains(got, "import pytesseract") || !strings.Contains(got, "import Pillow") || !strings.Contains(got, "import PIL") {
			t.Errorf("buildImportCheckScript(pytesseract, Pillow) missing expected imports:\n%q", got)
		}
	})
}
