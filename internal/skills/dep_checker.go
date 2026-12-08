package skills

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// depCheckTimeout bounds each python3/node dependency-check subprocess. It must
// comfortably exceed the cold-cache import time of heavyweight packages — e.g.
// anthropic pulls pydantic-core and takes ~4-5s even warm on low-clock CPUs, so
// the previous 5s budget caused flaky "missing" reports on such hardware.
const depCheckTimeout = 30 * time.Second

// CheckSkillDeps verifies all dependencies in a manifest are available.
// Returns (ok, missing) where missing lists unavailable dependencies.
// For Python packages, sets PYTHONPATH=ScriptsDir so local modules and stdlib
// are resolved natively — only truly missing pip packages are reported.
func CheckSkillDeps(m *SkillManifest) (bool, []string) {
	if m == nil || m.IsEmpty() {
		return true, nil
	}
	ensureNpmGlobalEnv()

	var missing []string

	// Check system binaries
	for _, bin := range m.Requires {
		if _, err := exec.LookPath(bin); err != nil {
			missing = append(missing, bin)
		}
	}

	// Check Python packages via import with PYTHONPATH set.
	// If python3 binary is absent, skip per-package listing — the "python3" binary
	// is already reported via m.Requires and is the root cause.
	if len(m.RequiresPython) > 0 {
		if _, err := exec.LookPath("python3"); err == nil {
			missing = append(missing, checkPythonPackages(m.RequiresPython, m.ScriptsDir)...)
		}
	}

	// Check Node packages.
	// If node binary is absent, skip per-package listing for the same reason.
	if len(m.RequiresNode) > 0 {
		if _, err := exec.LookPath("node"); err == nil {
			missing = append(missing, checkNodePackages(m.RequiresNode, m.ScriptsDir)...)
		}
	}

	return len(missing) == 0, missing
}

// buildImportCheckScript generates the python3 -c program that attempts each
// import and prints the declared name of every dependency that cannot be
// imported (the caller reports those as missing). Names with a differing pip
// import name get a mapped-import fallback before being declared missing.
func buildImportCheckScript(importNames []string) string {
	var sb strings.Builder
	for _, name := range importNames {
		if alt := pipToImportName(name); alt != "" {
			sb.WriteString(fmt.Sprintf(
				"try:\n import %[1]s\nexcept ImportError:\n try:\n  import %[2]s\n except ImportError:\n  print(%[1]q)\n",
				name, alt))
			continue
		}
		sb.WriteString(fmt.Sprintf("try:\n import %s\nexcept ImportError:\n print(%q)\n", name, name))
	}
	return sb.String()
}

// checkPythonPackages checks which Python import names are importable.
// Sets PYTHONPATH=scriptsDir so local modules resolve natively (no false positives).
// Manifest-declared deps carry pip names (e.g. "Pillow") that are not import
// names ("PIL"); each name gets a mapped-import fallback before being reported.
// Returns missing deps as "pip:<pip-package-name>".
func checkPythonPackages(importNames []string, scriptsDir string) []string {
	if len(importNames) == 0 {
		return nil
	}

	// Build a script that tries each import and prints failures
	script := buildImportCheckScript(importNames)

	ctx, cancel := context.WithTimeout(context.Background(), depCheckTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", "-c", script)
	// PYTHONPATH lets Python find local modules in scriptsDir — stdlib and local dirs
	// resolve natively, so only truly missing pip packages produce ImportError.
	// We filter the existing PYTHONPATH from os.Environ() to avoid duplicate-key issues
	// (on Linux, getenv() returns the first match, so appending would be silently ignored).
	if scriptsDir != "" {
		pythonpath := scriptsDir
		if existing := os.Getenv("PYTHONPATH"); existing != "" {
			pythonpath = existing + ":" + scriptsDir
		}
		baseEnv := make([]string, 0, len(os.Environ()))
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "PYTHONPATH=") {
				baseEnv = append(baseEnv, e)
			}
		}
		cmd.Env = append(baseEnv, "PYTHONPATH="+pythonpath)
	}

	out, err := cmd.Output()
	if err != nil {
		// Python itself failed — all packages are missing
		var missing []string
		for _, name := range importNames {
			missing = append(missing, "pip:"+importToPipName(name))
		}
		return missing
	}

	var missing []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			missing = append(missing, "pip:"+importToPipName(line))
		}
	}
	return missing
}

// checkNodePackages checks which Node packages are resolvable.
// Sets CWD to scriptsDir so local require() calls resolve correctly.
func checkNodePackages(packages []string, scriptsDir string) []string {
	if len(packages) == 0 {
		return nil
	}

	var sb strings.Builder
	for _, pkg := range packages {
		sb.WriteString(fmt.Sprintf("try{require.resolve('%s')}catch(e){console.log(%q)}\n", pkg, pkg))
	}

	ctx, cancel := context.WithTimeout(context.Background(), depCheckTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "node", "-e", sb.String())
	cmd.Env = npmCommandEnv()
	if scriptsDir != "" {
		cmd.Dir = scriptsDir
	}

	out, err := cmd.Output()
	if err != nil {
		var missing []string
		for _, pkg := range packages {
			missing = append(missing, "npm:"+pkg)
		}
		return missing
	}

	var missing []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			missing = append(missing, "npm:"+line)
		}
	}
	return missing
}

// pipImportNamePairs maps Python import names to their pip package names when
// the two differ. It is the single source of truth for both lookup directions:
// importToPipName (check output → install spec) and pipToImportName (manifest
// pip name → import fallback during the availability check).
var pipImportNamePairs = map[string]string{
	"cv2":         "opencv-python",
	"PIL":         "Pillow",
	"yaml":        "pyyaml",
	"sklearn":     "scikit-learn",
	"bs4":         "beautifulsoup4",
	"dateutil":    "python-dateutil",
	"dotenv":      "python-dotenv",
	"pptx":        "python-pptx",
	"docx":        "python-docx",
	"attr":        "attrs",
	"gi":          "PyGObject",
	"psycopg2":    "psycopg2-binary",
	"psycopg":     "psycopg[binary]",
	"MySQLdb":     "mysqlclient",
	"Crypto":      "pycryptodome",
	"serial":      "pyserial",
	"skimage":     "scikit-image",
	"Levenshtein": "python-Levenshtein",
}

// pipToImportNames is the inverse of pipImportNamePairs.
var pipToImportNames = func() map[string]string {
	m := make(map[string]string, len(pipImportNamePairs))
	for imp, pip := range pipImportNamePairs {
		m[pip] = imp
	}
	return m
}()

// importToPipName maps Python import names to their pip package names when they differ.
var importToPipName = func(importName string) string {
	if pip, ok := pipImportNamePairs[importName]; ok {
		return pip
	}
	return importName
}

// pipToImportName maps a pip package name to its Python import name when they
// differ, or "" when the pip name is itself importable / unknown. Results are
// always safe identifiers (sourced from pipImportNamePairs values).
var pipToImportName = func(pipName string) string {
	return pipToImportNames[pipName]
}

// FormatMissing formats a missing deps list into a human-readable string.
func FormatMissing(missing []string) string {
	return strings.Join(missing, ", ")
}
