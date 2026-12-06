package watercoolercli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestCollectProfileTrimsValues checks that values collectProfile gathers lose
// surrounding whitespace and newlines. An argument the caller already set stays
// as given. POSIX uses fake id, uname, and git at the front of PATH. Linux also
// fakes cmd.exe for the WSL path. Windows skips those fakes and sets USERNAME.
func TestCollectProfileTrimsValues(t *testing.T) {
	if runtime.GOOS == "windows" {
		const user = "  User Name  \r\n"
		t.Setenv("USERNAME", user)
		args := map[string]any{}
		collectProfile(t.Context(), args)
		if args["os_user"] != "User Name" {
			t.Fatalf("os_user = %#v, want %q", args["os_user"], "User Name")
		}
		const explicit = "  explicit  \r\n"
		given := map[string]any{"machine": explicit}
		collectProfile(t.Context(), given)
		if given["machine"] != explicit {
			t.Fatalf("explicit machine = %#v", given["machine"])
		}
		if given["os_user"] != "User Name" {
			t.Fatalf("os_user = %#v, want %q", given["os_user"], "User Name")
		}
		return
	}

	dir := t.TempDir()
	writeFakeCommand(t, dir, "id", `
if [ "$1" != "-un" ]; then
  exit 1
fi
printf '  alice  \r\n'
`)
	writeFakeCommand(t, dir, "uname", `
if [ "$1" != "-n" ]; then
  exit 1
fi
printf '  host-a  \r\n'
`)
	writeFakeCommand(t, dir, "git", `
case "$1" in
remote)
  if [ "$2" != "get-url" ] || [ "$3" != "origin" ]; then
    exit 1
  fi
  printf '  example.com/team/repo.git  \r\n'
  ;;
rev-parse)
  if [ "$2" != "--show-toplevel" ]; then
    exit 1
  fi
  printf '  /work/repo  \r\n'
  ;;
branch)
  if [ "$2" != "--show-current" ]; then
    exit 1
  fi
  printf '  feature  \r\n'
  ;;
*)
  exit 1
  ;;
esac
`)
	writeFakeCommand(t, dir, "cmd.exe", `
if [ "$1" != "/c" ]; then
  exit 1
fi
case "$2" in
"echo %USERNAME%")
  printf '  wsl-user  \r\n'
  ;;
hostname)
  printf '  wsl-host  \r\n'
  ;;
*)
  exit 1
  ;;
esac
`)
	// This directory is the whole PATH, so collectProfile cannot run the real git.
	t.Setenv("PATH", dir)
	t.Setenv("WSL_DISTRO_NAME", "")

	args := map[string]any{}
	collectProfile(t.Context(), args)
	want := map[string]string{
		"os_user": "alice",
		"machine": "host-a",
		"origin":  "example.com/team/repo.git",
		"folder":  "/work/repo",
		"branch":  "feature",
	}
	for key, value := range want {
		if args[key] != value {
			t.Fatalf("%s = %#v, want %q (collected %#v)", key, args[key], value, args)
		}
	}
	if _, ok := args["wsl_distro"]; ok {
		t.Fatalf("wsl_distro = %#v, want it unset", args["wsl_distro"])
	}

	const explicit = "  explicit  \r\n"
	given := map[string]any{"machine": explicit}
	collectProfile(t.Context(), given)
	if given["machine"] != explicit {
		t.Fatalf("explicit machine = %#v", given["machine"])
	}
	if given["os_user"] != "alice" || given["origin"] != "example.com/team/repo.git" || given["branch"] != "feature" {
		t.Fatalf("collected with an explicit machine = %#v", given)
	}

	if runtime.GOOS != "linux" {
		return
	}
	t.Setenv("WSL_DISTRO_NAME", "  TestDistro  \r\n")
	wsl := map[string]any{}
	collectProfile(t.Context(), wsl)
	if wsl["wsl_distro"] != "TestDistro" || wsl["os_user"] != "wsl-user" || wsl["machine"] != "wsl-host" {
		t.Fatalf("wsl profile = %#v", wsl)
	}
	if wsl["origin"] != "example.com/team/repo.git" || wsl["folder"] != "/work/repo" || wsl["branch"] != "feature" {
		t.Fatalf("wsl git profile = %#v", wsl)
	}
}

func writeFakeCommand(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}
