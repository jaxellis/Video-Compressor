package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed ffmpeg/windows/* ffmpeg/linux/*
var embeddedFS embed.FS

// Note: place platform-specific ffmpeg/ffprobe binaries under ffmpeg/<platform>/
// (windows, linux) before building to have them embedded. The program
// will extract the appropriate embedded binaries at runtime if needed.
const (
	// appVersion is the current program version. Bump as needed or override at build time with -ldflags
	appVersion = "0.1.0"
)

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func bytesFromMB(mb float64) int64 {
	return int64(mb * 1024 * 1024)
}

// parseDurationString converts an ffprobe duration string to float seconds
func parseDurationString(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty duration string")
	}
	return strconv.ParseFloat(s, 64)
}

// extractEmbedded extracts embedded ffmpeg binaries for the current platform into a temp dir and returns the paths for ffmpeg and ffprobe
func extractEmbedded() (ffmpegPath, ffprobePath string, cleanup func(), err error) {
	platform := runtime.GOOS
	base := fmt.Sprintf("ffmpeg/%s", platform)

	// prepare temp dir
	td, err := os.MkdirTemp("", "embedded-ffmpeg-*")
	if err != nil {
		return "", "", nil, err
	}
	cleanup = func() { os.RemoveAll(td) }

	entries, err := fs.ReadDir(embeddedFS, base)
	if err != nil {
		cleanup()
		return "", "", nil, err
	}

	for _, e := range entries {
		// copy files
		src := filepath.Join(base, e.Name())
		data, readErr := embeddedFS.ReadFile(src)
		if readErr != nil {
			cleanup()
			return "", "", nil, readErr
		}
		dest := filepath.Join(td, e.Name())
		if werr := os.WriteFile(dest, data, 0o755); werr != nil {
			cleanup()
			return "", "", nil, werr
		}
	}

	// Find ffmpeg/ffprobe in td
	ffmpegPath = filepath.Join(td, "ffmpeg")
	ffprobePath = filepath.Join(td, "ffprobe")
	if runtime.GOOS == "windows" {
		ffmpegPath += ".exe"
		ffprobePath += ".exe"
	}

	// If files don't exist with those names, try to find any file in td
	if _, statErr := os.Stat(ffmpegPath); os.IsNotExist(statErr) {
		// try to discover
		files, _ := os.ReadDir(td)
		for _, f := range files {
			name := strings.ToLower(f.Name())
			if strings.Contains(name, "ffmpeg") {
				ffmpegPath = filepath.Join(td, f.Name())
			}
			if strings.Contains(name, "ffprobe") {
				ffprobePath = filepath.Join(td, f.Name())
			}
		}
	}

	return ffmpegPath, ffprobePath, cleanup, nil
}

// readEmbeddedVersion tries to read a small version file embedded alongside the
// ffmpeg binaries at build time. It accepts several common filenames.
func readEmbeddedVersion(platform string) (string, error) {
	base := path.Join("ffmpeg", platform)
	candidates := []string{"VERSION", "version.txt", "ffmpeg-version.txt"}
	for _, c := range candidates {
		p := path.Join(base, c)
		data, err := embeddedFS.ReadFile(p)
		if err == nil {
			s := strings.TrimSpace(string(data))
			if s != "" {
				return s, nil
			}
		}
	}
	return "", errors.New("no embedded version file")
}

// fileModTime returns modification time of the given executable path, or zero time on error
func fileModTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// ffmpegVersion tries to run `ffmpeg -version` and parse a version string like "ffmpeg version N.N.N"
func ffmpegVersion(path string) (string, error) {
	cmd := exec.Command(path, "-version")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) == 0 {
		return "", errors.New("empty ffmpeg output")
	}
	// Example: "ffmpeg version 5.1.2-2023..."
	fields := strings.Fields(lines[0])
	for i, f := range fields {
		if strings.ToLower(f) == "version" && i+1 < len(fields) {
			return fields[i+1], nil
		}
	}
	return "", errors.New("version token not found")
}

// compareSemVer returns 1 if a>b, -1 if a<b, 0 if equal or indeterminate
func compareSemVer(a, b string) int {
	// Split on non-digit (simple)
	splitA := strings.Split(a, ".")
	splitB := strings.Split(b, ".")
	max := len(splitA)
	if len(splitB) > max {
		max = len(splitB)
	}
	for i := 0; i < max; i++ {
		ai := 0
		bi := 0
		if i < len(splitA) {
			fmt.Sscanf(splitA[i], "%d", &ai)
		}
		if i < len(splitB) {
			fmt.Sscanf(splitB[i], "%d", &bi)
		}
		if ai > bi {
			return 1
		}
		if ai < bi {
			return -1
		}
	}
	return 0
}

// printVersions prints the application version and the embedded ffmpeg version (if available).
func printVersions() {
	fmt.Printf("program version: %s\n", appVersion)
	// Embedded version (prefer packaged file, fall back to executable)
	embVer, embFileErr := readEmbeddedVersion(runtime.GOOS)
	if embFileErr == nil {
		fmt.Printf("embedded ffmpeg version (from file): %s\n", embVer)
	} else {
		embFF, _, cleanup, err := extractEmbedded()
		if err == nil {
			defer func() {
				if cleanup != nil {
					cleanup()
				}
			}()
			ver, err := ffmpegVersion(embFF)
			if err == nil {
				fmt.Printf("embedded ffmpeg version (from binary): %s\n", ver)
			} else {
				fmt.Println("embedded ffmpeg version: not available")
			}
		} else {
			fmt.Println("embedded ffmpeg version: not available")
		}
	}

	// Installed/system ffmpeg
	instFF, _, ok := detectInstalledFFmpeg()
	if ok {
		fmt.Printf("installed ffmpeg path: %s\n", instFF)
		if ver, err := ffmpegVersion(instFF); err == nil {
			fmt.Printf("installed ffmpeg version: %s\n", ver)
		} else {
			fmt.Printf("installed ffmpeg version: (failed to run) %v\n", err)
		}
	} else {
		fmt.Println("installed ffmpeg: not found in PATH")
	}
}

// detectInstalledFFmpeg returns installed ffmpeg and ffprobe paths if available
func detectInstalledFFmpeg() (ffmpegPath, ffprobePath string, ok bool) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", "", false
	}
	ffprobePath, err = exec.LookPath("ffprobe")
	if err != nil {
		// ffprobe may be missing; try to derive path
		ffprobePath = ffmpegPath // fall back; probe call may still fail
	}
	return ffmpegPath, ffprobePath, true
}

func fileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// probeDuration returns duration in seconds (float) using ffprobePath
func probeDuration(input string, ffprobePath string) (float64, error) {
	cmd := exec.Command(ffprobePath, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", input)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return 0, errors.New("ffprobe returned empty duration")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return f, nil
}

func detectHWEncoder(ffmpegPath string, useX264 bool) string {
	cmd := exec.Command(ffmpegPath, "-hwaccels")
	out, err := cmd.Output()
	if err != nil {
		return "" // fallback to CPU
	}
	txt := strings.ToLower(string(out))
	if strings.Contains(txt, "cuda") || strings.Contains(txt, "nvdec") {
		if useX264 {
			return "h264_nvenc"
		}
		return "hevc_nvenc"
	}
	if strings.Contains(txt, "qsv") {
		if useX264 {
			return "h264_qsv"
		}
		return "hevc_qsv"
	}
	if strings.Contains(txt, "dxva2") || strings.Contains(txt, "d3d11va") {
		if useX264 {
			return "h264_amf"
		}
		return "hevc_amf"
	}
	return ""
}

// buildFFmpegCmd constructs ffmpeg args to reach target size (approx) using a two-pass x265/x264 encode based on target size in bytes
func buildFFmpegCmd(input, output string, targetBytes int64, useX264 bool, ffmpegPath string, dur float64) (*exec.Cmd, error) {
	if dur <= 0 {
		return nil, errors.New("invalid duration for bitrate calculation")
	}

	// allocate bitrate same as before
	overheadFactor := 0.95
	targetBits := float64(targetBytes*8) * overheadFactor
	audioBits := 0.0 // no need, audio is copy
	videoBits := targetBits - audioBits
	videoKbps := videoBits / 1000.0 / dur

	// detect GPU encoder
	encoder := detectHWEncoder(ffmpegPath, useX264)
	if encoder == "" {
		if useX264 {
			encoder = "libx264"
		} else {
			encoder = "libx265"
		}
	}

	// keep audio original quality
	args := []string{
		"-y", "-i", input,
		"-c:v", encoder,
		"-b:v", fmt.Sprintf("%.0fk", videoKbps),
		"-c:a", "copy",
		output,
	}
	return exec.Command(ffmpegPath, args...), nil
}

func ensureOutputPath(out string) error {
	dir := filepath.Dir(out)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

func runCompression(input, output string, targetMB float64, useX264 bool, preferInstalled bool) error {
	if input == "" {
		return errors.New("input file required")
	}
	if targetMB <= 0 {
		return errors.New("target size must be > 0")
	}

	if output == "" {
		ext := strings.TrimSuffix(input, filepath.Ext(input))
		output = fmt.Sprintf("%s-compressed%s", ext, filepath.Ext(input))
	}

	targetBytes := bytesFromMB(targetMB)

	// ensure output dir exists
	if err := ensureOutputPath(output); err != nil {
		return err
	}

	// If output already exists, warn and overwrite
	if _, err := os.Stat(output); err == nil {
		log.Printf("output file %s exists, will be overwritten", output)
	}

	// Decide which ffmpeg/ffprobe to use
	installedFF, installedFP, installedOK := detectInstalledFFmpeg()

	var ffmpegExe, ffprobeExe string
	var cleanup func()

	if preferInstalled && installedOK {
		ffmpegExe = installedFF
		ffprobeExe = installedFP
		log.Printf("forcing installed ffmpeg: %s", ffmpegExe)
	} else {
		// Prefer embedded ffmpeg by default when available
		embeddedFFmpeg, embeddedFFprobe, embCleanup, embErr := extractEmbedded()
		if embErr == nil {
			cleanup = embCleanup
			ffmpegExe = embeddedFFmpeg
			ffprobeExe = embeddedFFprobe
		} else if installedOK {
			// Embedded not available, fall back to installed
			ffmpegExe = installedFF
			ffprobeExe = installedFP
		} else {
			return errors.New("no ffmpeg/ffprobe available: install FFmpeg or embed binaries under ffmpeg/<platform>/")
		}
	}

	defer func() {
		if cleanup != nil {
			cleanup()
		}
	}()

	log.Printf("using ffmpeg: %s, ffprobe: %s", ffmpegExe, ffprobeExe)

	// verify ffprobe works and get duration
	dur, err := probeDuration(input, ffprobeExe)
	if err != nil {
		return fmt.Errorf("ffprobe failed: %w", err)
	}

	// build the ffmpeg command with the chosen ffmpeg path and duration
	cmd, err := buildFFmpegCmd(input, output, targetBytes, useX264, ffmpegExe, dur)
	if err != nil {
		return err
	}

	// Stream ffmpeg output while capturing it for error reporting
	var outBuf bytes.Buffer
	// write both stdout and stderr to their respective std files and capture buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &outBuf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &outBuf)

	log.Printf("running ffmpeg with args: %v", cmd.Args)
	if err := cmd.Run(); err != nil {
		// include a preview of the ffmpeg output to help debugging
		outStr := outBuf.String()
		preview := outStr
		if len(preview) > 2000 {
			preview = preview[len(preview)-2000:]
		}
		return fmt.Errorf("ffmpeg failed: %w\nffmpeg output (tail):\n%s", err, preview)
	}

	// Check size
	sz, err := fileSize(output)
	if err != nil {
		return err
	}
	log.Printf("output size: %.2f MB (target %.2f MB)", float64(sz)/1024.0/1024.0, targetMB)

	return nil
}

func main() {
	// CLI flags
	var (
		outFlag        string
		sizeFlag       float64
		codecFlag      string
		showHelp       bool
		forceInstalled bool
		showVersion    bool
	)

	flag.StringVar(&outFlag, "o", "", "output file (optional)")
	flag.Float64Var(&sizeFlag, "size", 0, "target size in MB (required)")
	flag.StringVar(&codecFlag, "codec", "x265", "video codec: x265 (default) or x264")
	flag.BoolVar(&showHelp, "h", false, "show help")
	flag.BoolVar(&forceInstalled, "force-installed", false, "force using installed ffmpeg instead of embedded binary")
	flag.BoolVar(&showVersion, "v", false, "show version and exit (shorthand)")
	flag.BoolVar(&showVersion, "version", false, "show version and exit")
	flag.Parse()

	if showHelp {
		flag.Usage()
		return
	}

	if showVersion {
		printVersions()
		return
	}

	args := flag.Args()
	if len(args) < 1 {
		log.Fatalf("input file required. Usage: %s [flags] <input>", os.Args[0])
	}
	input := args[0]

	if sizeFlag <= 0 {
		log.Fatalf("-size is required and must be > 0")
	}

	useX264 := false
	if strings.ToLower(codecFlag) == "x264" {
		useX264 = true
	}

	log.Printf("input=%s output=%s targetMB=%.2f codec=%s", input, outFlag, sizeFlag, codecFlag)

	if err := runCompression(input, outFlag, sizeFlag, useX264, forceInstalled); err != nil {
		log.Fatalf("compression failed: %v", err)
	}

	log.Printf("done")
}
