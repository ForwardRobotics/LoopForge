//go:build unix

package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunCommandStopsBackgroundDescendants(t *testing.T) {
	root := t.TempDir()
	pidPath := filepath.Join(root, "pid")
	outputPath := filepath.Join(root, "output")
	cmd := exec.Command("sh", "-c", `sh -c 'while :; do printf x >> "$1"; sleep 0.02; done' sh "$2" & echo $! > "$1"; echo done`, "sh", pidPath, outputPath)
	if _, err := runCommand(cmd, nil); err != nil {
		t.Fatal(err)
	}
	rawPID, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	before, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	after, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before.Size() {
		t.Fatalf("background descendant kept writing after runCommand returned: size changed from %d to %d", before.Size(), after.Size())
	}
}
