// Package player provides media playback functionality.
package player

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/darkace1998/jw-scripts/internal/config"
	"github.com/darkace1998/jw-scripts/internal/util"
)

// VideoManager manages the video playback.
type VideoManager struct {
	wd        string
	replay    int
	cmd       []string
	verbose   bool
	dumpFile  string
	history   []string
	video     string
	pos       int
	startTime time.Time
	errors    int
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewVideoManager creates a new VideoManager.
func NewVideoManager(s *config.Settings) *VideoManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &VideoManager{
		wd:       s.WorkDir,
		replay:   30, // default replay time
		cmd:      []string{"mpv", "--start", "{}", "--no-terminal"},
		verbose:  s.Quiet < 1,
		dumpFile: filepath.Join(s.WorkDir, "dump.json"),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// SetCmd sets the video player command.
func (m *VideoManager) SetCmd(cmd []string) {
	if len(cmd) > 0 {
		m.cmd = cmd
	}
}

// SetReplay sets the replay time in seconds.
func (m *VideoManager) SetReplay(replay int) {
	m.replay = replay
}

// Run starts the video player loop. On SIGINT or SIGTERM the running player
// is stopped and the current position is saved so playback resumes there.
func (m *VideoManager) Run() error {
	if err := m.readDump(); err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "could not read dump file: %v\n", err)
		}
	}
	// A video from the dump file may have been deleted since
	if m.video != "" {
		if _, err := os.Stat(m.video); err != nil {
			m.video = ""
			m.pos = 0
		}
	}

	// The signal handler only cancels the context; all state is owned by
	// this goroutine, which saves it once the player has stopped.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)
	defer m.cancel()

	go func() {
		select {
		case <-sigChan:
			fmt.Fprintln(os.Stderr, "\nReceived shutdown signal, saving state...")
			m.cancel()
		case <-m.ctx.Done():
		}
	}()

	showMsg := true
	for {
		select {
		case <-m.ctx.Done():
			return nil
		default:
			if m.setRandomVideo() {
				if err := m.playVideo(); err != nil {
					return err
				}
				showMsg = true
			} else {
				if showMsg {
					fmt.Fprintln(os.Stderr, "no videos to play yet")
					showMsg = false
				}
				// Use a timer with context to allow cancellation during sleep
				select {
				case <-time.After(10 * time.Second):
				case <-m.ctx.Done():
					return nil
				}
			}
		}
	}
}

// Stop gracefully stops the video manager
func (m *VideoManager) Stop() {
	m.cancel()
}

func (m *VideoManager) readDump() error {
	data, err := os.ReadFile(m.dumpFile)
	if err != nil {
		return err
	}

	var dump struct {
		Video   string   `json:"video"`
		Pos     int      `json:"pos"`
		History []string `json:"history"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		return err
	}

	m.video = dump.Video
	m.pos = dump.Pos
	m.history = dump.History
	return nil
}

func (m *VideoManager) writeDump() error {
	dump := struct {
		Video   string   `json:"video"`
		Pos     int      `json:"pos"`
		History []string `json:"history"`
	}{
		Video:   m.video,
		Pos:     m.calculatePos(),
		History: m.history,
	}

	data, err := json.Marshal(dump)
	if err != nil {
		return err
	}

	return os.WriteFile(m.dumpFile, data, 0o600)
}

func (m *VideoManager) setRandomVideo() bool {
	if m.video != "" {
		m.startTime = time.Now()
		return true
	}

	files, err := m.listVideos()
	if err != nil || len(files) == 0 {
		return false
	}

	// #nosec G404 - math/rand is fine for shuffling playback order; not security-sensitive
	rand.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })

	for _, vid := range files {
		if !util.Contains(m.history, vid) {
			m.video = vid
			m.pos = 0
			return true
		}
	}

	// Every video is in the history (the others were deleted, say): play the
	// one that was played longest ago
	lastPlayed := make(map[string]int)
	for i, vid := range m.history {
		lastPlayed[vid] = i
	}
	oldest := files[0]
	for _, vid := range files[1:] {
		if lastPlayed[vid] < lastPlayed[oldest] {
			oldest = vid
		}
	}
	m.video = oldest
	m.pos = 0
	return true
}

func (m *VideoManager) calculatePos() int {
	if !m.startTime.IsZero() {
		p := int(time.Since(m.startTime).Seconds()) + m.pos - m.replay
		if p < 0 {
			p = 0
		}
		return p
	}
	return 0
}

func (m *VideoManager) playVideo() error {
	// Set before the first dump, which would otherwise count the previous
	// video's playing time towards this one
	m.startTime = time.Now()
	if err := m.writeDump(); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "playing: %s\n", filepath.Base(m.video))

	cmdArgs := make([]string, len(m.cmd))
	for i, arg := range m.cmd {
		cmdArgs[i] = strings.Replace(arg, "{}", fmt.Sprintf("%d", m.pos), 1)
	}
	cmdArgs = append(cmdArgs, m.video)

	// The player is killed when the manager is stopped (e.g. on SIGTERM)
	// #nosec G204 - Command is user-configurable via CLI flags for media player functionality
	cmd := exec.CommandContext(m.ctx, cmdArgs[0], cmdArgs[1:]...)
	if m.verbose {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}

	err := cmd.Run()
	if m.ctx.Err() != nil {
		// Interrupted: keep the video unfinished and remember the position
		return m.writeDump()
	}
	if err != nil {
		// Don't treat player exit as a fatal error
		fmt.Fprintf(os.Stderr, "video player error: %v\n", err)
	}

	if m.calculatePos() == 0 {
		m.errors++
	} else {
		m.errors = 0
	}
	if m.errors > 10 {
		return fmt.Errorf("video player restarting too quickly")
	}

	m.addToHistory(m.video)
	m.video = ""
	return nil
}

func (m *VideoManager) addToHistory(video string) {
	m.history = append(m.history, video)
	files, err := m.listVideos()
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not list videos: %v\n", err)
		return
	}
	maxLen := len(files) / 2
	if len(m.history) > maxLen {
		m.history = m.history[len(m.history)-maxLen:]
	}
}

func (m *VideoManager) listVideos() ([]string, error) {
	var videos []string
	files, err := os.ReadDir(m.wd)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".mp4") {
			videos = append(videos, filepath.Join(m.wd, file.Name()))
		}
	}
	return videos, nil
}
