package localization

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// errorFactories are the user-facing (4xx) error constructors whose second
// argument is a translation key that is shown to the client. Their messages are
// resolved through localization.Translate, so a snake_case key passed here must
// have an entry in translations.json or it leaks raw to the user.
var errorFactories = map[string]bool{
	"NewValidationError":      true,
	"NewNotFoundError":        true,
	"NewForbiddenError":       true,
	"NewUnauthorizedError":    true,
	"NewConflictError":        true,
	"NewPaymentRequiredError": true,
}

// snakeKey matches message values that are translation keys (lowercase letters,
// digits and underscores) rather than literal English prose.
var snakeKey = regexp.MustCompile(`^[a-z0-9_]+$`)

type usedKey struct {
	key string
	pos string
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod (module root)")
		}
		dir = parent
	}
}

func funcName(e ast.Expr) string {
	switch fn := e.(type) {
	case *ast.Ident: // e.g. NewForbiddenError(...) inside the errors package
		return fn.Name
	case *ast.SelectorExpr: // e.g. apperrors.NewForbiddenError(...)
		return fn.Sel.Name
	}
	return ""
}

// collectErrorMessageKeys walks every non-test .go file in the module and
// returns the snake_case message keys passed to the user-facing error
// constructors.
func collectErrorMessageKeys(t *testing.T) []usedKey {
	t.Helper()
	root := moduleRoot(t)
	fset := token.NewFileSet()
	var found []usedKey

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "vendor" || (len(name) > 1 && strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			t.Fatalf("parse %s: %v", path, perr)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 || !errorFactories[funcName(call.Fun)] {
				return true
			}
			lit, ok := call.Args[1].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			val, uerr := strconv.Unquote(lit.Value)
			if uerr != nil {
				return true
			}
			if snakeKey.MatchString(val) {
				found = append(found, usedKey{key: val, pos: fset.Position(lit.Pos()).String()})
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk module: %v", err)
	}
	return found
}

// TestEveryErrorMessageKeyIsTranslated is the regression guard for the class of
// bug where a snake_case error key is passed to a New*Error constructor but has
// no entry in translations.json, so Translate() leaks the raw key to the client.
// Every such key must exist under both "en" and "hr".
func TestEveryErrorMessageKeyIsTranslated(t *testing.T) {
	if err := InitTranslations(); err != nil {
		t.Fatalf("InitTranslations: %v", err)
	}
	mu.RLock()
	en := translations["en"]
	hr := translations["hr"]
	mu.RUnlock()

	keys := collectErrorMessageKeys(t)
	if len(keys) == 0 {
		t.Fatal("found no error message keys — the AST walk is likely broken")
	}

	for _, uk := range keys {
		if _, ok := en[uk.key]; !ok {
			t.Errorf("error key %q is missing from \"en\" in translations.json (used at %s)", uk.key, uk.pos)
		}
		if _, ok := hr[uk.key]; !ok {
			t.Errorf("error key %q is missing from \"hr\" in translations.json (used at %s)", uk.key, uk.pos)
		}
	}
}

func TestNoEmptyTranslations(t *testing.T) {
	if err := InitTranslations(); err != nil {
		t.Fatalf("InitTranslations: %v", err)
	}
	mu.RLock()
	defer mu.RUnlock()
	for lang, m := range translations {
		for k, v := range m {
			if strings.TrimSpace(v) == "" {
				t.Errorf("empty translation for key %q in %q", k, lang)
			}
		}
	}
}
