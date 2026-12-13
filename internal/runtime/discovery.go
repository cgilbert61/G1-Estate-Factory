package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

// DiscoveryDir returns the directory for local estate discovery descriptors.
// Uses G1_ESTATES_DISCOVERY_DIR if set (tests & DooD container mounts); otherwise ~/.g1/estates.
func DiscoveryDir() (string, error) {
	if env := strings.TrimSpace(os.Getenv("G1_ESTATES_DISCOVERY_DIR")); env != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home for ~/.g1/estates: %w", err)
	}
	return filepath.Join(home, ".g1", "estates"), nil
}

// WriteDiscovery writes ~/.g1/estates/<estate-id>.json on `estate-factory up`.
// Contains metadata and filesystem paths only — NEVER embedded truth data.
func WriteDiscovery(estateDir string, window model.ScheduleWindow) (*model.DiscoveryDescriptor, error) {
	discDir, err := DiscoveryDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(discDir, 0o755); err != nil {
		return nil, fmt.Errorf("create discovery dir %s: %w", discDir, err)
	}

	meta, err := readTruthHeader(estateDir)
	if err != nil {
		return nil, err
	}
	estateID := meta.EstateName
	if estateID == "" {
		estateID = filepath.Base(estateDir)
	}

	hostRoot := ResolveVolumeRoot(estateDir)
	joinHost := func(sub string) string {
		if strings.TrimSpace(os.Getenv("ESTATE_HOST_DIR")) != "" {
			base := strings.TrimRight(strings.ReplaceAll(hostRoot, "\\", "/"), "/")
			return base + "/" + sub
		}
		return filepath.Join(hostRoot, sub)
	}

	desc := &model.DiscoveryDescriptor{
		SchemaVersion: "1.0",
		EstateID:      estateID,
		EstateName:    meta.EstateName,
		Size:          meta.Size,
		Industry:      meta.Industry,
		Seed:          meta.Seed,
		Epoch:         meta.Epoch,
		EstateDir:     hostRoot,
		ScopePath:     joinHost("scope.json"),
		DeclaredPath:  joinHost("declared.json"),
		SoftwareDir:   joinHost("software"),
		TruthPath:     joinHost("truth.json"),
		Window:        window,
		Profiles:      model.ProfilesForWindow(window),
		UpAt:          time.Now().UTC().Format(time.RFC3339),
	}

	raw, err := json.MarshalIndent(desc, "", "  ")
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	dest := filepath.Join(discDir, estateID+".json")
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		return nil, fmt.Errorf("write discovery descriptor %s: %w", dest, err)
	}
	return desc, nil
}

// RemoveDiscovery deletes ~/.g1/estates/<estate-id>.json on `estate-factory down`.
func RemoveDiscovery(estateDir string) error {
	discDir, err := DiscoveryDir()
	if err != nil {
		return err
	}
	estateID := filepath.Base(estateDir)
	if meta, err := readTruthHeader(estateDir); err == nil && meta.EstateName != "" {
		estateID = meta.EstateName
	}
	dest := filepath.Join(discDir, estateID+".json")
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove discovery descriptor %s: %w", dest, err)
	}
	return nil
}

// ReadDiscovery returns the active discovery descriptor for an estate if currently registered.
func ReadDiscovery(estateDir string) (*model.DiscoveryDescriptor, string, error) {
	discDir, err := DiscoveryDir()
	if err != nil {
		return nil, "", err
	}
	estateID := filepath.Base(estateDir)
	if meta, err := readTruthHeader(estateDir); err == nil && meta.EstateName != "" {
		estateID = meta.EstateName
	}
	dest := filepath.Join(discDir, estateID+".json")
	raw, err := os.ReadFile(dest)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, dest, nil
		}
		return nil, dest, err
	}
	var desc model.DiscoveryDescriptor
	if err := json.Unmarshal(raw, &desc); err != nil {
		return nil, dest, err
	}
	return &desc, dest, nil
}

type truthHeader struct {
	EstateName string         `json:"estate_name"`
	Size       model.Size     `json:"size"`
	Industry   model.Industry `json:"industry"`
	Seed       string         `json:"seed"`
	Epoch      string         `json:"epoch"`
}

func readTruthHeader(estateDir string) (truthHeader, error) {
	raw, err := os.ReadFile(filepath.Join(estateDir, "truth.json"))
	if err != nil {
		return truthHeader{}, fmt.Errorf("read truth.json header: %w", err)
	}
	var h truthHeader
	if err := json.Unmarshal(raw, &h); err != nil {
		return truthHeader{}, fmt.Errorf("parse truth.json header: %w", err)
	}
	return h, nil
}
