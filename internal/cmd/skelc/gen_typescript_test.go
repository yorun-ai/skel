package skelc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/internal/cmd/skelc/output"
)

func TestRunSkelcGenTS(t *testing.T) {
	dir := t.TempDir()
	tsOut := t.TempDir()
	writeCLIFile(t, dir+"/domain.skel", `domain demo.user`)

	result := Run([]string{"gen", "ts", "--api", "--skel-in", dir, "--ts-out", tsOut})
	assertGenerationResult(t, result)
	assertFileMissing(t, filepath.Join(tsOut, "package.json"))
}

func TestRunSkelcGenTSPackageNames(t *testing.T) {
	dir := t.TempDir()
	writeCLIFile(t, dir+"/domain.skel", `domain demo.user`)
	for _, test := range []struct {
		flags []string
		want  string
	}{
		{[]string{"--ts-package-scope", "@acme"}, "@acme/demo-userapi"},
		{[]string{"--ts-package-prefix", "sdk"}, "sdkdemo-userapi"},
		{[]string{"--ts-package-prefix", "sdk-"}, "sdk-demo-userapi"},
		{[]string{"--ts-package-scope", "@acme", "--ts-package-prefix", "sdk-"}, "@acme/sdk-demo-userapi"},
		{[]string{"--ts-package-scope", "@acme", "--ts-package-name", "@custom/user"}, "@custom/user"},
	} {
		t.Run(test.want, func(t *testing.T) {
			out := t.TempDir()
			args := append([]string{"gen", "ts-package", "--api", "--skel-in", dir, "--ts-out", out}, test.flags...)
			assertGenerationResult(t, Run(args))
			data, err := os.ReadFile(filepath.Join(out, "package.json"))
			if err != nil {
				t.Fatal(err)
			}
			var pkg struct{ Name string }
			if err := json.Unmarshal(data, &pkg); err != nil || pkg.Name != test.want {
				t.Fatalf("package name = %q, want %q, err = %v", pkg.Name, test.want, err)
			}
		})
	}
}

func TestRunSkelcGenTSUsesFlagNamesForSharedValidationErrors(t *testing.T) {
	dir := t.TempDir()
	writeCLIFile(t, dir+"/domain.skel", `domain demo.user`)
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "missing module identity",
			args:     []string{"gen", "ts-package", "--api", "--skel-in", dir, "--ts-out", t.TempDir()},
			expected: "missing flag ts-package-name, ts-package-scope or ts-package-prefix",
		},
		{
			name:     "module requires module output",
			args:     []string{"gen", "ts", "--api", "--skel-in", dir, "--ts-out", t.TempDir(), "--ts-package-name", "@acme/user"},
			expected: "flag provided but not defined: -ts-package-name",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Run(test.args)
			assertCommandErrorMessage(t, result, test.expected)
		})
	}
}

func TestRunSkelcGenTSApi(t *testing.T) {
	dir := t.TempDir()
	tsOut := t.TempDir()
	writeCLIFile(t, dir+"/domain.skel", `domain demo.user`)
	writeCLIFile(t, dir+"/actor.skel", `domain demo.user

pub actor ClientActor {
}
`)
	writeCLIFile(t, dir+"/types.skel", `domain demo.user

pub enum UserStatus {
    ACTIVE
}

pub data User {
    status: UserStatus
}

pub data PublicUnused {
    id: int
}

data InternalUser {
    id: int
}
`)
	writeCLIFile(t, dir+"/service.skel", `domain demo.user

api service UserApiService {
    auth required
    for ClientActor

    method getUser {
        output User
    }
}

pub service InternalService {

    method getUser {
        output User
    }
}
`)

	result := Run([]string{"gen", "ts", "--api", "--skel-in", dir, "--ts-out", tsOut})

	if result.ExitCode != ExitCodeSuccess {
		t.Fatalf("unexpected exit code: %d, stderr=%q", result.ExitCode, result.Stderr)
	}
	dataContent, err := os.ReadFile(filepath.Join(tsOut, "data.ts"))
	if err != nil {
		t.Fatalf("read generated data.ts: %v", err)
	}
	if !strings.Contains(string(dataContent), "export type PublicUnused = {") {
		t.Fatalf("expected API TypeScript to include unreachable pub data: %s", string(dataContent))
	}
	if strings.Contains(string(dataContent), "InternalUser") {
		t.Fatalf("did not expect non-pub data in generated data.ts: %s", string(dataContent))
	}
	serviceContent, err := os.ReadFile(filepath.Join(tsOut, "service.ts"))
	if err != nil {
		t.Fatalf("read generated service.ts: %v", err)
	}
	if !strings.Contains(string(serviceContent), "createUserApiService") {
		t.Fatalf("expected API service client in generated service.ts: %s", string(serviceContent))
	}
	if strings.Contains(string(serviceContent), "createInternalService") {
		t.Fatalf("did not expect backend service client in generated service.ts: %s", string(serviceContent))
	}
	specContent, err := os.ReadFile(filepath.Join(tsOut, "spec.ts"))
	if err != nil {
		t.Fatalf("read generated spec.ts: %v", err)
	}
	if !strings.Contains(string(specContent), "UserApiServiceSpec") {
		t.Fatalf("expected API service spec in generated spec.ts: %s", string(specContent))
	}
	if strings.Contains(string(specContent), "InternalServiceSpec") {
		t.Fatalf("did not expect backend service spec in generated spec.ts: %s", string(specContent))
	}
}

func TestRunSkelcGenTSRequiresApiAndRejectsPub(t *testing.T) {
	dir := t.TempDir()
	writeCLIFile(t, filepath.Join(dir, "domain.skel"), "domain demo.order")
	for _, test := range []struct {
		name    string
		flags   []string
		code    output.ErrorCode
		message string
	}{
		{name: "missing api", code: output.ErrorCodeCompilationFailed, message: "TypeScript generation requires api"},
		{name: "rejects pub", flags: []string{"--pub"}, code: output.ErrorCodeInvalidArgument, message: "flag provided but not defined: -pub"},
		{name: "rejects api with pub", flags: []string{"--api", "--pub"}, code: output.ErrorCodeInvalidArgument, message: "flag provided but not defined: -pub"},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := append([]string{"gen", "ts", "--skel-in", dir, "--ts-out", t.TempDir()}, test.flags...)
			result := Run(args)
			commandError := decodeCommandError(t, result)
			if result.ExitCode != ExitCodeError || result.Stderr != "" ||
				commandError.Code != test.code || commandError.Message != test.message {
				t.Fatalf("unexpected command error: %+v", result)
			}
		})
	}
	for _, command := range []string{"ts", "ts-package"} {
		help := Run([]string{"gen", command, "--help"})
		if help.ExitCode != ExitCodeSuccess || !strings.Contains(help.Stdout, "--api") ||
			strings.Contains(help.Stdout, "--pub") || strings.Contains(help.Stdout, "--ts-as-module") {
			t.Fatalf("unexpected %s options: %s", command, help.Stdout)
		}
		for _, flag := range []string{"--ts-package-name ", "--ts-package-scope ", "--ts-package-prefix "} {
			if strings.Contains(help.Stdout, flag) != (command == "ts-package") {
				t.Fatalf("unexpected visibility for %s in %s help: %s", flag, command, help.Stdout)
			}
		}
	}
}

func TestRunSkelcGenTSEmptyPackageReplacesPreviousDeclarations(t *testing.T) {
	for _, command := range []string{"ts", "ts-package"} {
		t.Run(command, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(t.TempDir(), "typescript")
			input := filepath.Join(dir, "contracts.skel")
			args := []string{"gen", command, "--api", "--skel-in", input, "--ts-out", out}
			if command == "ts-package" {
				args = append(args, "--ts-package-name", "@acme/empty")
			}
			writeCLIFile(t, input, "domain demo.empty\n\npub data Visible {\n value: string\n}\n")
			assertGenerationResult(t, Run(args))
			for _, name := range []string{"data.ts", "service.ts", "spec.ts"} {
				if _, err := os.Stat(filepath.Join(out, name)); err != nil {
					t.Fatal(err)
				}
			}
			writeCLIFile(t, filepath.Join(out, "notes.txt"), "user-owned\n")
			// A domain can contain declarations but expose no TypeScript API.
			writeCLIFile(t, input, "domain demo.empty\n\ndata Internal {\n value: string\n}\n")
			assertGenerationResult(t, Run(args))
			index, err := os.ReadFile(filepath.Join(out, "index.ts"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(index), "export {};") || strings.Contains(string(index), "export *") {
				t.Fatalf("unexpected empty entry point: %s", index)
			}
			for _, name := range []string{"data.ts", "service.ts", "spec.ts"} {
				assertFileMissing(t, filepath.Join(out, name))
			}
			if content, err := os.ReadFile(filepath.Join(out, "notes.txt")); err != nil || string(content) != "user-owned\n" {
				t.Fatalf("user file changed: %q, %v", content, err)
			}
			if command == "ts-package" {
				content, err := os.ReadFile(filepath.Join(out, "package.json"))
				if err != nil {
					t.Fatal(err)
				}
				var pkg struct {
					Name    string `json:"name"`
					Exports map[string]struct {
						Types   string `json:"types"`
						Default string `json:"default"`
					} `json:"exports"`
				}
				if err := json.Unmarshal(content, &pkg); err != nil {
					t.Fatal(err)
				}
				if pkg.Name != "@acme/empty" || pkg.Exports["."].Types != "./index.ts" || pkg.Exports["."].Default != "./index.ts" {
					t.Fatalf("unexpected empty package metadata: %s", content)
				}
			} else {
				assertFileMissing(t, filepath.Join(out, "package.json"))
			}
			assertGenerationResult(t, Run(args))
			repeated, err := os.ReadFile(filepath.Join(out, "index.ts"))
			if err != nil || string(repeated) != string(index) {
				t.Fatalf("empty output is not stable: %q, %v", repeated, err)
			}
		})
	}
}
