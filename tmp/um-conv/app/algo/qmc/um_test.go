package qmc

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.um-react.app/um/um-conv/app/cmd"
	"git.um-react.app/um/um-conv/app/protocol"
)

func TestGetMusicExEkeyReportsMissingTool(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-qmpc-mmkv-cli.exe")
	algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: missing},
	})

	_, err := algo.GetMusicExEkeyByMediaFilename("media.mflac", 0)
	if err == nil {
		t.Fatal("expected missing qmpc-mmkv-cli error")
	}
	for _, part := range []string{"MusicEx", "qmpc-mmkv-cli"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("error %q does not contain %q", err, part)
		}
	}
}

func TestGetMusicExEkeySerializesConcurrentCalls(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	algo := NewQMPCAlgo(t.Context(), &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	})

	var inFlight, maxInFlight, runCalls atomic.Int32
	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var firstOnce sync.Once

	algo.run = func(_ context.Context, program string, args []string) (cmd.CallResult, error) {
		if program != mmkv {
			return cmd.CallResult{}, fmt.Errorf("unexpected program %q, want %q", program, mmkv)
		}
		wantArgs := []string{"-o", "-", "-f", "plaintext"}
		if !reflect.DeepEqual(args, wantArgs) {
			return cmd.CallResult{}, fmt.Errorf("args = %q, want %q", args, wantArgs)
		}
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer inFlight.Add(-1)

		attempt := runCalls.Add(1)
		if attempt == 1 {
			firstOnce.Do(func() { close(firstEntered) })
			<-releaseFirst
			return cmd.CallResult{ExitCode: 5}, nil
		}
		time.Sleep(10 * time.Millisecond)
		return cmd.CallResult{
			Stdout: "a.mflac\nekey-a.mflac\nb.mflac\nekey-b.mflac\nc.mflac\nekey-c.mflac\n",
		}, nil
	}

	type result struct {
		ekey string
		err  error
	}
	files := []struct {
		name    string
		retries int
	}{
		{name: "a.mflac", retries: 1},
		{name: "b.mflac", retries: 1},
		{name: "c.mflac", retries: 0},
	}
	results := make([]result, len(files))
	var wg sync.WaitGroup

	// Start the first lookup and wait until it holds ekeyMu inside algo.run.
	wg.Add(1)
	go func() {
		defer wg.Done()
		ekey, err := algo.GetMusicExEkeyByMediaFilename(files[0].name, files[0].retries)
		results[0] = result{ekey: ekey, err: err}
	}()

	<-firstEntered

	// Launch additional concurrent lookups while the first lookup is still running.
	for i := 1; i < len(files); i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ekey, err := algo.GetMusicExEkeyByMediaFilename(files[idx].name, files[idx].retries)
			results[idx] = result{ekey: ekey, err: err}
		}(i)
	}

	time.Sleep(20 * time.Millisecond)
	close(releaseFirst)
	wg.Wait()

	if got := maxInFlight.Load(); got != 1 {
		t.Fatalf("max in-flight calls = %d, want 1", got)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls = %d, want 2 (initial exit-5 + 1 retry)", got)
	}
	for i, f := range files {
		if results[i].err != nil {
			t.Fatalf("%s error = %v", f.name, results[i].err)
		}
		wantEkey := "ekey-" + f.name
		if results[i].ekey != wantEkey {
			t.Fatalf("%s ekey = %q, want %q", f.name, results[i].ekey, wantEkey)
		}
	}

	if _, err := algo.GetMusicExEkeyByMediaFilename("missing.mflac", 1); err == nil || !strings.Contains(err.Error(), "ekey not found") {
		t.Fatalf("missing.mflac error = %v, want ekey not found", err)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after missing lookup = %d, want 2", got)
	}
}

func TestGetMusicExEkeyCachesFailurePerSession(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	settings := &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	}

	algo := NewQMPCAlgo(t.Context(), settings)
	var runCalls atomic.Int32
	algo.run = func(_ context.Context, _ string, _ []string) (cmd.CallResult, error) {
		runCalls.Add(1)
		return cmd.CallResult{ExitCode: 5}, nil
	}

	_, err1 := algo.GetMusicExEkeyByMediaFilename("a.mflac", 1)
	if err1 == nil {
		t.Fatal("expected error on first lookup")
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after first failure = %d, want 2", got)
	}

	_, err2 := algo.GetMusicExEkeyByMediaFilename("b.mflac", 1)
	if err2 == nil || err2.Error() != err1.Error() {
		t.Fatalf("second lookup error = %v, want cached %v", err2, err1)
	}
	if got := runCalls.Load(); got != 2 {
		t.Fatalf("runCalls after second lookup = %d, want 2 (cached failure)", got)
	}

	// A new QMPCAlgo session should invoke qmpc-mmkv-cli again.
	algo2 := NewQMPCAlgo(t.Context(), settings)
	var runCalls2 atomic.Int32
	algo2.run = func(_ context.Context, _ string, _ []string) (cmd.CallResult, error) {
		runCalls2.Add(1)
		return cmd.CallResult{Stdout: "b.mflac\nekey-b\n"}, nil
	}
	ekey, err := algo2.GetMusicExEkeyByMediaFilename("b.mflac", 1)
	if err != nil || ekey != "ekey-b" {
		t.Fatalf("new session lookup = %q, %v", ekey, err)
	}
	if got := runCalls2.Load(); got != 1 {
		t.Fatalf("runCalls2 = %d, want 1", got)
	}
}

func TestGetMusicExEkeySkipsRunWhenCancelledWhileWaiting(t *testing.T) {
	mmkv := fakeExecutable(t, "qmpc-mmkv-cli.exe")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	algo := NewQMPCAlgo(ctx, &protocol.Settings{
		Binaries: protocol.BinariesSettings{QmpcMmkvCli: mmkv},
	})

	firstEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	var runCalls atomic.Int32

	algo.run = func(_ context.Context, _ string, args []string) (cmd.CallResult, error) {
		runCalls.Add(1)
		close(firstEntered)
		<-releaseFirst
		return cmd.CallResult{ExitCode: 1}, context.Canceled
	}

	var wg sync.WaitGroup
	var err1, err2 error

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err1 = algo.GetMusicExEkeyByMediaFilename("a.mflac", 0)
	}()

	<-firstEntered

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err2 = algo.GetMusicExEkeyByMediaFilename("b.mflac", 0)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()
	close(releaseFirst)
	wg.Wait()

	if !errors.Is(err1, context.Canceled) {
		t.Fatalf("err1 = %v, want context.Canceled", err1)
	}
	if !errors.Is(err2, context.Canceled) {
		t.Fatalf("err2 = %v, want context.Canceled", err2)
	}
	if got := runCalls.Load(); got != 1 {
		t.Fatalf("runCalls = %d, want 1 (waiting caller must skip run after cancel)", got)
	}
}
