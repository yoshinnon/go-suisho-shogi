package engine

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// LevelConfig は AI レベルごとのエンジン設定
type LevelConfig struct {
	DepthLimit int
	ThinkMS    int // 思考時間 (ms)
}

var levelConfigs = map[int]LevelConfig{
	1:  {DepthLimit: 1, ThinkMS: 100},
	2:  {DepthLimit: 2, ThinkMS: 300},
	3:  {DepthLimit: 3, ThinkMS: 500},
	4:  {DepthLimit: 4, ThinkMS: 1000},
	5:  {DepthLimit: 5, ThinkMS: 2000},
	6:  {DepthLimit: 7, ThinkMS: 3000},
	7:  {DepthLimit: 9, ThinkMS: 5000},
	8:  {DepthLimit: 12, ThinkMS: 7000},
	9:  {DepthLimit: 15, ThinkMS: 10000},
	10: {DepthLimit: 0, ThinkMS: 15000}, // 0 = 無制限
}

// Engine は水匠（やねうら王）エンジンとの通信を管理する
type Engine struct {
	cmd     *exec.Cmd
	stdin   *bufio.Writer
	stdout  *bufio.Scanner
	mu      sync.Mutex
	ready   bool
	evalDir string
	hashMB  int
	threads int
}

// New はエンジンプロセスを起動し USI ハンドシェイクを完了する
func New(ctx context.Context, binaryPath, evalDir string, hashMB, threads int) (*Engine, error) {
	cmd := exec.CommandContext(ctx, binaryPath)

	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("StdinPipe: %w", err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("StdoutPipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("engine start: %w", err)
	}

	e := &Engine{
		cmd:     cmd,
		stdin:   bufio.NewWriter(stdinPipe),
		stdout:  bufio.NewScanner(stdoutPipe),
		evalDir: evalDir,
		hashMB:  hashMB,
		threads: threads,
	}

	if err := e.init(ctx); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("engine init: %w", err)
	}

	return e, nil
}

// init は USI ハンドシェイクとオプション設定を行う
func (e *Engine) init(ctx context.Context) error {
	// usi コマンド送信
	if err := e.send("usi"); err != nil {
		return err
	}
	if err := e.waitFor(ctx, "usiok", 10*time.Second); err != nil {
		return fmt.Errorf("usiok timeout: %w", err)
	}

	// オプション設定
	opts := []string{
		fmt.Sprintf("setoption name EvalDir value %s", e.evalDir),
		fmt.Sprintf("setoption name Hash value %d", e.hashMB),
		fmt.Sprintf("setoption name Threads value %d", e.threads),
		"setoption name NetworkDelay value 0",
		"setoption name NetworkDelay2 value 0",
	}
	for _, opt := range opts {
		if err := e.send(opt); err != nil {
			return err
		}
	}

	// isready
	if err := e.send("isready"); err != nil {
		return err
	}
	if err := e.waitFor(ctx, "readyok", 30*time.Second); err != nil {
		return fmt.Errorf("readyok timeout: %w", err)
	}

	e.ready = true
	slog.Info("engine initialized", "evalDir", e.evalDir, "hash", e.hashMB)
	return nil
}

// BestMove は現在の局面から最善手を返す
// sfen: 現在の局面SFEN
// moves: 開始局面からの指し手列（USI形式、スペース区切り）
// level: AI レベル 1-10
func (e *Engine) BestMove(ctx context.Context, sfen, moves string, level int) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.ready {
		return "", fmt.Errorf("engine not ready")
	}

	cfg, ok := levelConfigs[level]
	if !ok {
		cfg = levelConfigs[5]
	}

	// 局面設定
	posCmd := fmt.Sprintf("position sfen %s", sfen)
	if moves != "" {
		posCmd += " moves " + moves
	}
	if err := e.send(posCmd); err != nil {
		return "", err
	}

	// レベルに応じた深さ制限設定
	if cfg.DepthLimit > 0 {
		if err := e.send(fmt.Sprintf("setoption name Depth_Limit value %d", cfg.DepthLimit)); err != nil {
			return "", err
		}
	}

	// 思考開始（byoyomi: 1手あたりの制限時間）
	goCmd := fmt.Sprintf("go btime 0 wtime 0 byoyomi %d", cfg.ThinkMS)
	if err := e.send(goCmd); err != nil {
		return "", err
	}

	// bestmove を待つ
	timeout := time.Duration(cfg.ThinkMS)*time.Millisecond + 5*time.Second
	bestMove, err := e.readBestMove(ctx, timeout)
	if err != nil {
		return "", err
	}

	// 新しい局面の前に usinewgame は不要（局面は position で毎回上書き）
	return bestMove, nil
}

// Close はエンジンプロセスを終了する
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()

	_ = e.send("quit")
	done := make(chan struct{})
	go func() {
		_ = e.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = e.cmd.Process.Kill()
	}
	slog.Info("engine stopped")
}

// ── 内部ヘルパー ──────────────────────────────────────────────────────────────

func (e *Engine) send(cmd string) error {
	_, err := fmt.Fprintln(e.stdin, cmd)
	if err != nil {
		return fmt.Errorf("engine send %q: %w", cmd, err)
	}
	return e.stdin.Flush()
}

func (e *Engine) waitFor(ctx context.Context, keyword string, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() {
		for e.stdout.Scan() {
			line := strings.TrimSpace(e.stdout.Text())
			slog.Debug("engine>>", "line", line)
			if strings.HasPrefix(line, keyword) {
				done <- nil
				return
			}
		}
		done <- fmt.Errorf("engine stdout closed before %q", keyword)
	}()

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("timeout waiting for %q", keyword)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *Engine) readBestMove(ctx context.Context, timeout time.Duration) (string, error) {
	done := make(chan string, 1)
	errCh := make(chan error, 1)

	go func() {
		for e.stdout.Scan() {
			line := strings.TrimSpace(e.stdout.Text())
			slog.Debug("engine>>", "line", line)
			if strings.HasPrefix(line, "bestmove") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					done <- parts[1]
					return
				}
			}
		}
		errCh <- fmt.Errorf("engine stdout closed before bestmove")
	}()

	select {
	case move := <-done:
		return move, nil
	case err := <-errCh:
		return "", err
	case <-time.After(timeout):
		// タイムアウト時は stop を送って bestmove を促す
		_ = e.send("stop")
		select {
		case move := <-done:
			return move, nil
		case <-time.After(3 * time.Second):
			return "", fmt.Errorf("bestmove timeout")
		}
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
