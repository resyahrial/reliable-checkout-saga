package testingrules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMockeryConfigurationExists(t *testing.T) {
	t.Parallel()

	if _, err := os.Stat(filepath.Join(repoRoot(t), ".mockery.yml")); err != nil {
		t.Fatalf("expected .mockery.yml to exist: %v", err)
	}
}

func TestModulesDefineServiceOwnedRepositoryContracts(t *testing.T) {
	t.Parallel()

	modules := []string{"order", "inventory", "payment", "ledger", "notification", "saga"}
	root := repoRoot(t)

	for _, module := range modules {
		module := module
		t.Run(module, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(root, "internal", "modules", module, "service", "service.go")
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("expected service-owned repository contract file %q: %v", path, err)
			}
		})
	}
}

func TestModulesProvideGeneratedServiceMocks(t *testing.T) {
	t.Parallel()

	modules := []string{"order", "inventory", "payment", "ledger", "notification", "saga"}
	root := repoRoot(t)

	for _, module := range modules {
		module := module
		t.Run(module, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(root, "internal", "modules", module, "service", "mocks", "repository.go")
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("expected generated service mock %q: %v", path, err)
			}
		})
	}
}

func TestNoControllerRepositoryOrGeneratedCodeTestsExist(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	blocked := []string{
		filepath.Join(root, "internal", "modules", "*", "controller", "*_test.go"),
		filepath.Join(root, "internal", "modules", "*", "repository", "*_test.go"),
		filepath.Join(root, "internal", "modules", "*", "api", "**", "*_test.go"),
	}

	for _, pattern := range blocked {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatalf("glob %q: %v", pattern, err)
		}

		if len(matches) != 0 {
			t.Fatalf("expected no blocked test files for pattern %q, found %v", pattern, matches)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
