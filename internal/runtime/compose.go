package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/emitter"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

// ContainerStatus reports the live Docker state of a single estate service.
type ContainerStatus struct {
	Name       string `json:"name"`
	Service    string `json:"service"`
	State      string `json:"state"`
	Status     string `json:"status"`
	Publishers string `json:"publishers,omitempty"`
}

// Up starts the live-tier containers for an estate matching the requested --at schedule window.
func Up(ctx context.Context, estateDir string, window model.ScheduleWindow) (string, error) {
	composePath := filepath.Join(estateDir, "docker-compose.yml")
	if _, err := os.Stat(composePath); err != nil {
		return "", fmt.Errorf("docker-compose.yml not found in %s: %w", estateDir, err)
	}

	// Ensure custom local images exist (auto-build if repo images/ directory is accessible)
	if err := EnsureLiveImages(ctx); err != nil {
		return "", err
	}

	args := []string{"compose", "-f", composePath}
	for _, p := range model.ProfilesForWindow(window) {
		args = append(args, "--profile", string(p))
	}
	args = append(args, "up", "-d", "--remove-orphans")

	out, err := runDocker(ctx, estateDir, args...)
	if err != nil {
		return out, fmt.Errorf("docker compose up failed: %w\n%s", err, out)
	}

	// Brief readiness wait so live ports are accepting connections
	time.Sleep(1500 * time.Millisecond)

	// Register local discovery descriptor (~/.g1/estates/<estate-id>.json)
	if _, err := WriteDiscovery(estateDir, window); err != nil {
		return out, fmt.Errorf("live tier started but failed to write discovery descriptor: %w", err)
	}
	return out, nil
}

// Down cleanly removes all live containers, networks, volumes, and the local discovery descriptor.
func Down(ctx context.Context, estateDir string) (string, error) {
	composePath := filepath.Join(estateDir, "docker-compose.yml")
	if _, err := os.Stat(composePath); err != nil {
		return "", fmt.Errorf("docker-compose.yml not found in %s: %w", estateDir, err)
	}

	args := []string{
		"compose", "-f", composePath,
		"--profile", string(model.ProfileAlways),
		"--profile", string(model.ProfileWindowOvernight),
		"--profile", string(model.ProfileWindowDR),
		"down", "-v", "--remove-orphans",
	}
	out, err := runDocker(ctx, estateDir, args...)
	_ = RemoveDiscovery(estateDir)
	if err != nil {
		return out, fmt.Errorf("docker compose down failed: %w\n%s", err, out)
	}
	return out, nil
}

// Status returns the live container status for an estate via `docker compose ps`.
func Status(ctx context.Context, estateDir string) ([]ContainerStatus, error) {
	composePath := filepath.Join(estateDir, "docker-compose.yml")
	if _, err := os.Stat(composePath); err != nil {
		return nil, fmt.Errorf("docker-compose.yml not found in %s: %w", estateDir, err)
	}
	args := []string{
		"compose", "-f", composePath,
		"--profile", string(model.ProfileAlways),
		"--profile", string(model.ProfileWindowOvernight),
		"--profile", string(model.ProfileWindowDR),
		"ps", "-a", "--format", "json",
	}
	out, err := runDocker(ctx, estateDir, args...)
	if err != nil {
		return nil, fmt.Errorf("docker compose ps failed: %w\n%s", err, out)
	}
	var results []ContainerStatus
	trimmed := strings.TrimSpace(out)
	if trimmed == "" {
		return results, nil
	}
	// docker compose ps --format json outputs NDJSON (one object per line) or a JSON array
	if strings.HasPrefix(trimmed, "[") {
		var raw []map[string]any
		if err := json.Unmarshal([]byte(trimmed), &raw); err == nil {
			for _, m := range raw {
				results = append(results, parsePSMap(m))
			}
			return results, nil
		}
	}
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err == nil {
			results = append(results, parsePSMap(m))
		}
	}
	return results, nil
}

func parsePSMap(m map[string]any) ContainerStatus {
	str := func(k string) string {
		if v, ok := m[k]; ok && v != nil {
			return fmt.Sprint(v)
		}
		return ""
	}
	return ContainerStatus{
		Name:       str("Name"),
		Service:    str("Service"),
		State:      str("State"),
		Status:     str("Status"),
		Publishers: str("Ports"),
	}
}

// EnsureLiveImages verifies that the custom slim TLS, OpenSSH, and stock OpenSSL/nginx images
// exist locally, building them automatically from images/ if missing.
func EnsureLiveImages(ctx context.Context) error {
	needTLS := !imageExists(ctx, emitter.TLSServerImage)
	needSSH := !imageExists(ctx, emitter.SSHServerImage)
	needNginx := !imageExists(ctx, emitter.NginxImage)
	if !needTLS && !needSSH && !needNginx {
		return nil
	}
	repoRoot := findRepoRoot()
	if repoRoot == "" {
		return fmt.Errorf("live images (%s / %s / %s) are not built and repo images/ directory was not found; build them first",
			emitter.TLSServerImage, emitter.SSHServerImage, emitter.NginxImage)
	}
	if needTLS {
		df := filepath.Join(repoRoot, "images", "tls-server", "Dockerfile")
		cmd := exec.CommandContext(ctx, "docker", "build", "-t", emitter.TLSServerImage, "-f", df, repoRoot)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w\n%s", emitter.TLSServerImage, err, string(out))
		}
	}
	if needSSH {
		df := filepath.Join(repoRoot, "images", "ssh-server", "Dockerfile")
		cmd := exec.CommandContext(ctx, "docker", "build", "-t", emitter.SSHServerImage, "-f", df, repoRoot)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w\n%s", emitter.SSHServerImage, err, string(out))
		}
	}
	if needNginx {
		df := filepath.Join(repoRoot, "images", "nginx-openssl", "Dockerfile")
		cmd := exec.CommandContext(ctx, "docker", "build", "-t", emitter.NginxImage, "-f", df, repoRoot)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w\n%s", emitter.NginxImage, err, string(out))
		}
	}
	return nil
}

func imageExists(ctx context.Context, img string) bool {
	cmd := exec.CommandContext(ctx, "docker", "image", "inspect", img)
	return cmd.Run() == nil
}

func findRepoRoot() string {
	candidates := []string{".", "/app"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe), filepath.Dir(filepath.Dir(exe)))
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "images", "tls-server", "Dockerfile")); err == nil {
			return c
		}
	}
	return ""
}

// ResolveVolumeRoot translates an estate directory into a host-side path when running inside
// a Docker-out-of-Docker (DooD) container with ESTATE_HOST_DIR + ESTATE_CONTAINER_DIR configured.
func ResolveVolumeRoot(estateDir string) string {
	hostBase := strings.TrimSpace(os.Getenv("ESTATE_HOST_DIR"))
	if hostBase == "" {
		abs, err := filepath.Abs(estateDir)
		if err != nil {
			return estateDir
		}
		return abs
	}
	containerBase := strings.TrimSpace(os.Getenv("ESTATE_CONTAINER_DIR"))
	if containerBase == "" {
		containerBase = "/estates"
	}
	absEstate, err := filepath.Abs(estateDir)
	if err != nil {
		absEstate = estateDir
	}
	rel, err := filepath.Rel(containerBase, absEstate)
	if err != nil || strings.HasPrefix(rel, "..") {
		return hostBase
	}
	if rel == "." {
		return hostBase
	}
	// Preserve forward slashes so Docker Desktop on Windows & Linux handles bind paths cleanly
	hostBase = strings.TrimRight(strings.ReplaceAll(hostBase, "\\", "/"), "/")
	rel = strings.ReplaceAll(rel, "\\", "/")
	return hostBase + "/" + rel
}

func runDocker(ctx context.Context, estateDir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	env := append([]string(nil), os.Environ()...)
	if strings.TrimSpace(os.Getenv("ESTATE_HOST_DIR")) != "" {
		env = append(env, "ESTATE_VOLUME_ROOT="+ResolveVolumeRoot(estateDir))
	}
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
