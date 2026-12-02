package skelc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/cmd/skelc/output"
	codegenoutput "go.yorun.ai/skel/internal/codegen/output"
)

func TestRunSkelcCompilationFailurePreservesOutputs(t *testing.T) {
	for _, kind := range []string{"go", "go-module", "ts", "skel"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			entry := filepath.Join(root, "order.skel")
			out := filepath.Join(root, "out")
			pubOut := filepath.Join(root, "pub")
			writeCLIFile(t, entry, "domain demo.order\npub service BackendService { method ping {} }\n")
			args := []string{"gen", kind, "--skel-in", entry}
			switch kind {
			case "go":
				args = append(args, "--go-out", out)
			case "go-module":
				args = append(args, "--go-out", out, "--go-module-path", "example.com/order", "--go-pub-out", pubOut, "--go-pub-module-path", "example.com/orderpub")
			case "ts":
				args = append(args, "--api", "--ts-out", out)
			case "skel":
				args = append(args, "--pub", "--skel-out", out)
			}
			if result := Run(args); result.ExitCode != ExitCodeSuccess {
				t.Fatalf("initial generation failed: %+v", result)
			}
			writeCLIFile(t, entry, "domain demo.order\npub service BackendService { method ping { output Missing } }\n")
			before := map[string]string{}
			err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() {
					return nil
				}
				data, err := os.ReadFile(path)
				before[path] = string(data)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			result := Run(args)
			failure := decodeCommandError(t, result)
			if result.ExitCode != ExitCodeError || failure.Code != output.ErrorCodeCompilationFailed || !strings.Contains(result.Stderr, `"severity":"error"`) {
				t.Fatalf("expected compilation failure: %+v", result)
			}
			for path, want := range before {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Fatalf("compilation failure changed %s: %v", path, err)
				}
			}
		})
	}
}

func TestRunSkelcGenGoWritesWarningsToDefaultJSONLLogs(t *testing.T) {
	dir, goOut := newGenFixture(t)
	writeCLIFile(t, dir+"/.hidden.skel", `domain demo.user`)

	result := Run([]string{"gen", "go", "--skel-in", dir, "--go-out", goOut})
	generated := new(output.GenerationResult)
	if err := json.Unmarshal([]byte(result.Stdout), generated); err != nil {
		t.Fatal(err)
	}
	var warning struct {
		Level    string `json:"level"`
		Code     string `json:"code"`
		Severity string `json:"severity"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(result.Stderr)), &warning); err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != ExitCodeSuccess || !generated.Generated ||
		warning.Level != "warn" || warning.Code != "loader.ignored-hidden-file" || warning.Severity != "warning" {
		t.Fatalf("unexpected generation result: %+v", result)
	}
}

func TestRunSkelcGenGoSupportsTextLogs(t *testing.T) {
	dir, goOut := newGenFixture(t)
	writeCLIFile(t, dir+"/.hidden.skel", `domain demo.user`)

	result := Run([]string{"--log-format", "text", "gen", "go", "--skel-in", dir, "--go-out", goOut})
	if result.ExitCode != ExitCodeSuccess || !strings.HasPrefix(result.Stderr, "[W] ") ||
		!strings.Contains(result.Stderr, ".hidden.skel ignored (HIDDEN_FILE)") {
		t.Fatalf("unexpected text generation log: %+v", result)
	}
}

func TestRunSkelcGenGoClassifiesOutputFailures(t *testing.T) {
	dir := t.TempDir()
	writeCLIFile(t, filepath.Join(dir, "domain.skel"), `domain demo.user`)
	blockedParent := filepath.Join(t.TempDir(), "blocked")
	writeCLIFile(t, blockedParent, "not a directory")

	result := Run([]string{"gen", "go", "--skel-in", dir, "--go-out", filepath.Join(blockedParent, "skeled")})
	commandError := decodeCommandError(t, result)
	if result.ExitCode != ExitCodeError || commandError.Code != output.ErrorCodeCommandFailed {
		t.Fatalf("expected generation output failure: %+v", result)
	}
}

func TestRunSkelcGenGoPreservesUnmanagedOutput(t *testing.T) {
	dir, goOut := newGenFixture(t)
	writeCLIFile(t, filepath.Join(goOut, ".hidden"), "hidden")
	writeCLIFile(t, filepath.Join(goOut, ".hidden-dir", "old.go"), "old")
	writeCLIFile(t, filepath.Join(goOut, "old.go"), "old")

	result := Run([]string{"gen", "go", "--skel-in", dir, "--go-out", goOut})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	assertFileContains(t, filepath.Join(goOut, ".hidden"), "hidden")
	assertFileContains(t, filepath.Join(goOut, ".hidden-dir", "old.go"), "old")
	assertFileContains(t, filepath.Join(goOut, "old.go"), "old")
	assertFileContains(t, filepath.Join(goOut, "doc.go"), "package skeled")
	assertFileContains(t, filepath.Join(goOut, "doc.go"), codegenoutput.GeneratedFileMarker)
}

func TestRunSkelcGenGoModule(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go-module", "--skel-in", dir, "--go-out", goOut, "--go-module-prefix", "github.com/acme/skel"})
	assertGenerationResult(t, result)
	assertFileContains(t, filepath.Join(goOut, "go.mod"), "go.yorun.ai/vine v0.33.0")
}

func TestRunSkelcGenGoImportsExistingPublicPackage(t *testing.T) {
	root := t.TempDir()
	contract := filepath.Join(root, "order.skel")
	writeCLIFile(t, contract, `domain demo.order
pub data Order { id: string }
data Receipt { order: Order }
pub service LookupService { method get { output Order } }
pub event OrderChangedEvent { payload { order: Order } }
`)
	const pubPath = "example.com/shop/contracts"
	public := filepath.Join(root, "contracts")
	assertGenerationResult(t, Run([]string{"gen", "go-module", "--pub", "--skel-in", contract,
		"--go-pub-out", public, "--go-pub-module-path", pubPath}))
	assertFileContains(t, filepath.Join(public, "go.mod"), "module "+pubPath)
	assertFileContains(t, filepath.Join(public, "data.go"), "type Order struct")
	assertFileContains(t, filepath.Join(public, "service.go"), "rpc.ServiceSpecTypeClient")

	for _, command := range []string{"go", "go-module"} {
		t.Run(command, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "skeled")
			args := []string{"gen", command, "--skel-in", contract, "--go-out", out}
			if command == "go-module" {
				args = append(args, "--go-module-path", "example.com/shop/order", "--go-pub-import", pubPath+"@v1.2.3")
			} else {
				args = append(args, "--go-pub-import", pubPath)
			}
			assertGenerationResult(t, Run(args))
			assertFileGoSourceContains(t, filepath.Join(out, "pub.go"),
				`import orderpub "example.com/shop/contracts"`, "type Order = orderpub.Order",
				"type LookupServiceClient = orderpub.LookupServiceClient",
				"type OrderChangedEvent = orderpub.OrderChangedEvent",
				"type OrderChangedEventListenerER = orderpub.OrderChangedEventListenerER",
				"type DefaultOrderChangedEventListenerER = orderpub.DefaultOrderChangedEventListenerER")
			assertFileContains(t, filepath.Join(out, "data.go"), "type Receipt struct")
			assertFileContains(t, filepath.Join(out, "service.go"), "rpc.ServiceSpecTypeServer")
			if command == "go-module" {
				assertFileContains(t, filepath.Join(out, "go.mod"), pubPath+" v1.2.3")
			} else {
				assertFileMissing(t, filepath.Join(out, "go.mod"))
			}
		})
	}
}

func TestRunSkelcGenGoModulePubDerivesModulePath(t *testing.T) {
	dir, out := newGenFixture(t)
	assertGenerationResult(t, Run([]string{"gen", "go-module", "--pub", "--skel-in", dir,
		"--go-pub-out", out, "--go-module-prefix", "example.com/gen"}))
	assertFileContains(t, filepath.Join(out, "go.mod"), "module example.com/gen/demo/userpub")
}

func TestRunSkelcGenGoModulePubValidatesOutputFlags(t *testing.T) {
	dir, out := newGenFixture(t)
	for _, test := range []struct {
		name    string
		flags   []string
		message string
	}{
		{"missing output", []string{"--go-pub-module-path", "example.com/userpub"}, "missing flag go-pub-out"},
		{"missing module", []string{"--go-pub-out", out}, "missing flag go-pub-module-path or go-module-prefix"},
		{"invalid module", []string{"--go-pub-out", out, "--go-pub-module-path", "example.com/userpub/"}, "flag go-pub-module-path must not end with /"},
		{"API and public", []string{"--api", "--go-pub-out", out, "--go-pub-module-path", "example.com/userpub"}, "api and pub are mutually exclusive"},
		{"regular output", []string{"--go-out", out, "--go-pub-module-path", "example.com/userpub"},
			"--pub uses --go-pub-out and --go-pub-module-path instead of --go-out and --go-module-path"},
		{"regular module", []string{"--go-pub-out", out, "--go-module-path", "example.com/userpub"},
			"--pub uses --go-pub-out and --go-pub-module-path instead of --go-out and --go-module-path"},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := []string{"gen", "go-module", "--pub", "--skel-in", dir}
			assertCommandErrorMessage(t, Run(append(args, test.flags...)), test.message)
			assertFileMissing(t, out)
		})
	}
}

func TestRunSkelcGenGoModuleWithGoVineVersion(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go-module", "--skel-in", dir, "--go-out", goOut, "--go-module-prefix", "github.com/acme/skel", "--go-vine-version", "v1.2.3"})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	assertFileContains(t, filepath.Join(goOut, "go.mod"), "go.yorun.ai/vine v1.2.3")
}

func TestRunSkelcGenGoModuleRejectsLowGoVineVersion(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go-module", "--skel-in", dir, "--go-out", goOut, "--go-module-prefix", "github.com/acme/skel", "--go-vine-version", "v0.31.2"})

	assertCommandErrorMessage(t, result, "go-vine-version v0.31.2 is lower than minimum v0.33.0")
}

func TestRunSkelcGenGoModuleRejectsGoVineVersionWithoutVPrefix(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go-module", "--skel-in", dir, "--go-out", goOut, "--go-module-prefix", "github.com/acme/skel", "--go-vine-version", "1.2.3"})

	assertCommandErrorMessage(t, result, "go-vine-version 1.2.3 must be v-prefixed semantic version")
}

func TestRunSkelcGenGoRendersDescriptor(t *testing.T) {
	dir, goOut := newGenFixture(t)
	writeCLIFile(t, dir+"/types.skel", `domain demo.user

pub data User {
    id: string
}
`)

	result := Run([]string{"gen", "go", "--skel-in", dir, "--go-out", goOut})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	original := ldModuleVersion
	t.Cleanup(func() { ldModuleVersion = original })
	ldModuleVersion = "v9.9.9"
	result = Run([]string{"gen", "go", "--skel-in", dir, "--go-out", goOut})
	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	assertFileGoSourceContains(t, filepath.Join(goOut, "descriptor.go"),
		`Name: "demo.user"`,
		`CompilerVersion: "v9.9.9"`)
}

func TestRunSkelcGenGoRejectsModuleFlags(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go", "--go-module-path", "example.com/invalid", "--skel-in", dir, "--go-out", goOut})

	assertCommandErrorMessage(t, result, "flag provided but not defined: -go-module-path")
}

func TestRunSkelcGenGoModuleRejectsMissingModulePrefix(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{"gen", "go-module", "--skel-in", dir, "--go-out", goOut})

	assertCommandErrorMessage(t, result, "missing flag go-module-path or go-module-prefix")
}

func TestRunSkelcGenGoModuleUsesFlagNameForSharedValidationError(t *testing.T) {
	dir, goOut := newGenFixture(t)

	result := Run([]string{
		"gen", "go-module", "--skel-in", dir, "--go-out", goOut,
		"--go-module-prefix", "github.com/acme/skel/",
	})

	assertCommandErrorMessage(t, result, "flag go-module-prefix must not end with /")
}

func TestRunSkelcGenGoModuleWithSkelImportAndGoImport(t *testing.T) {
	root := t.TempDir()
	userDir := filepath.Join(root, "user")
	bookerDir := filepath.Join(root, "booker")
	goOut := filepath.Join(root, "booker_gen")
	writeCLIFile(t, filepath.Join(userDir, "domain.skel"), `domain user`)
	writeCLIFile(t, filepath.Join(userDir, "types.skel"), `domain user

pub data UserSummary {
    userId: int
}
`)
	writeCLIFile(t, filepath.Join(bookerDir, "domain.skel"), `domain booker

import user as account
`)
	writeCLIFile(t, filepath.Join(bookerDir, "types.skel"), `domain booker

pub data LoanRecord {
    borrower: account.UserSummary
}
`)

	result := Run([]string{
		"gen", "go-module",
		"--skel-in", bookerDir,
		"--go-out", goOut,
		"--skel-import", "user=" + userDir,
		"--go-import", "user=go.yorun.ai/app/vine/demo/userpub",
		"--go-module-path", "go.yorun.ai/app/vine/demo/bookerpub",
	})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	dataContent, err := os.ReadFile(filepath.Join(goOut, "data.go"))
	if err != nil {
		t.Fatalf("read generated data.go: %v", err)
	}
	if !strings.Contains(string(dataContent), `account "go.yorun.ai/app/vine/demo/userpub"`) {
		t.Fatalf("expected user import in generated data.go: %s", string(dataContent))
	}
	if !strings.Contains(string(dataContent), "Borrower account.UserSummary") {
		t.Fatalf("expected external user type in generated data.go: %s", string(dataContent))
	}
	goModContent, err := os.ReadFile(filepath.Join(goOut, "go.mod"))
	if err != nil {
		t.Fatalf("read generated go.mod: %v", err)
	}
	if !strings.Contains(string(goModContent), "module go.yorun.ai/app/vine/demo/bookerpub") {
		t.Fatalf("unexpected go.mod content: %s", string(goModContent))
	}
}

func TestRunSkelcGenGoModuleWithDefaultSkelImportUsesPubPackageName(t *testing.T) {
	root := t.TempDir()
	userDir := filepath.Join(root, "user")
	bookerDir := filepath.Join(root, "booker")
	goOut := filepath.Join(root, "booker_gen")
	writeCLIFile(t, filepath.Join(userDir, "domain.skel"), `domain user`)
	writeCLIFile(t, filepath.Join(userDir, "types.skel"), `domain user

pub data UserSummary {
    userId: int
}
`)
	writeCLIFile(t, filepath.Join(bookerDir, "domain.skel"), `domain booker

import user
`)
	writeCLIFile(t, filepath.Join(bookerDir, "types.skel"), `domain booker

pub data LoanRecord {
    borrower: user.UserSummary
}
`)

	result := Run([]string{
		"gen", "go-module",
		"--skel-in", bookerDir,
		"--go-out", goOut,
		"--skel-import", "user=" + userDir,
		"--go-module-prefix", "go.yorun.ai/app/vine/demo",
	})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	dataContent, err := os.ReadFile(filepath.Join(goOut, "data.go"))
	if err != nil {
		t.Fatalf("read generated data.go: %v", err)
	}
	if !strings.Contains(string(dataContent), `"go.yorun.ai/app/vine/demo/userpub"`) {
		t.Fatalf("expected user import in generated data.go: %s", string(dataContent))
	}
	if strings.Contains(string(dataContent), `user "go.yorun.ai/app/vine/demo/userpub"`) {
		t.Fatalf("expected user import without alias in generated data.go: %s", string(dataContent))
	}
	if !strings.Contains(string(dataContent), "Borrower userpub.UserSummary") {
		t.Fatalf("expected external userpub type in generated data.go: %s", string(dataContent))
	}
}
