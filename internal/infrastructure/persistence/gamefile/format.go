package gamefile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	gameAgg "GList/internal/domain/aggregate/game"
)

func readState(path string, mode gameAgg.CatalogMode) (diskState, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return diskState{}, false, nil
	}
	if err != nil {
		return diskState{}, false, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return diskState{}, false, errors.New("catalog file must be a regular non-symlink file")
	}
	if info.Size() > maxStoreSize {
		return diskState{}, false, errors.New("catalog file exceeds 64 MiB")
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return diskState{}, false, fmt.Errorf("open catalog data directory: %w", err)
	}
	file, err := root.Open(filepath.Base(path))
	if err != nil {
		return diskState{}, false, errors.Join(fmt.Errorf("open catalog file: %w", err), root.Close())
	}
	content, readErr := io.ReadAll(io.LimitReader(file, maxStoreSize+1))
	fileErr := file.Close()
	rootErr := root.Close()
	if readErr != nil || fileErr != nil || rootErr != nil {
		return diskState{}, false, errors.Join(readErr, fileErr, rootErr)
	}
	if len(content) > maxStoreSize {
		return diskState{}, false, errors.New("catalog file exceeds 64 MiB")
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	var state diskState
	if err = decoder.Decode(&state); err != nil {
		return diskState{}, false, fmt.Errorf("decode catalog JSON: %w", err)
	}
	if err = decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return diskState{}, false, errors.New("catalog has trailing JSON values")
		}
		return diskState{}, false, fmt.Errorf("read catalog trailing data: %w", err)
	}
	if err = validateDiskState(state, mode); err != nil {
		return diskState{}, false, err
	}
	return state, true, nil
}

func validateDiskState(state diskState, mode gameAgg.CatalogMode) error {
	if state.SchemaVersion != gameAgg.CatalogSchemaVersion || state.Mode != mode || state.LegacyGames == nil || state.Catalog.Mode != mode {
		return errors.New("unsupported or inconsistent catalog schema/mode")
	}
	if err := state.Catalog.Validate(); err != nil {
		return fmt.Errorf("validate catalog data: %w", err)
	}
	for id, record := range state.LegacyGames {
		if id == "" || record.ID != id {
			return fmt.Errorf("invalid legacy game key %q", id)
		}
		if _, err := gameAgg.RestoreGame(record); err != nil {
			return fmt.Errorf("validate legacy game %q: %w", id, err)
		}
	}
	return nil
}

func writeState(path string, state diskState) (err error) {
	if err = rejectSymlink(path); err != nil {
		return err
	}
	content, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode catalog JSON: %w", err)
	}
	content = append(content, '\n')
	if len(content) > maxStoreSize {
		return errors.New("catalog exceeds 64 MiB")
	}
	directory := filepath.Dir(path)
	temporary, err := os.CreateTemp(directory, ".game-catalog-*.tmp")
	if err != nil {
		return fmt.Errorf("create catalog transaction file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer func() {
		if removeErr := os.Remove(temporaryPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("remove unfinished catalog transaction: %w", removeErr))
		}
	}()
	if err = temporary.Chmod(0o600); err != nil {
		return errors.Join(fmt.Errorf("secure catalog transaction file: %w", err), temporary.Close())
	}
	var written int
	if written, err = temporary.Write(content); err != nil {
		return errors.Join(fmt.Errorf("write catalog transaction file: %w", err), temporary.Close())
	}
	if written != len(content) {
		return errors.Join(io.ErrShortWrite, temporary.Close())
	}
	if err = temporary.Sync(); err != nil {
		return errors.Join(fmt.Errorf("sync catalog transaction file: %w", err), temporary.Close())
	}
	if err = temporary.Close(); err != nil {
		return fmt.Errorf("close catalog transaction file: %w", err)
	}
	if err = rejectSymlink(path); err != nil {
		return err
	}
	if err = os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace catalog file: %w", err)
	}
	return nil
}

func rejectSymlink(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("catalog path must be a regular non-symlink file")
	}
	return nil
}
